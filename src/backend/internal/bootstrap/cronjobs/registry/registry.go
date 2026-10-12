package registry

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cleanupexportobjects "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/cleanup_export_objects"
	collectenstruprices "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/collect_enstru_prices"
	compareowsjournalshadow "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/compare_ows_journal_shadow"
	processacceleratedpayments "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_accelerated_payments"
	processanomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_anomalous_prices"
	processcontractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_contract_fragmentation"
	processcontractsumincrease "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_contract_sum_increase"
	processjointbidders "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_joint_bidders"
	processminimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_minimal_dumping"
	processpartnershipintensity "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_partnership_intensity"
	processriskindicator "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_risk_indicator"
	processsuperdumping "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_super_dumping"
	processsuspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_suspicious_contracts"
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	activetendersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/active_tenders"
	analyticsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/analytics"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	rnurepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/rnu"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	syncpipelinerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const expiredCacheCleanupBatchSize = 5000

// Queues are the concurrency lanes. A job never waits behind another lane.
const (
	// QueueAnalysis runs heavy SQL inside PostgreSQL and is sized to the database.
	QueueAnalysis = "analysis"
	// QueueIngest waits on the procurement source and must not hold an analysis slot.
	QueueIngest = "ingest"
	// QueueMaintenance holds short housekeeping and monitoring jobs.
	QueueMaintenance = "maintenance"
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type Queries interface {
	activetendersrepo.Queries
	collectenstruprices.Queries
	compareowsjournalshadow.Queries
	processacceleratedpayments.Queries
	analyticsrepo.Queries
	processanomalousprices.Queries
	processcontractfragmentation.Queries
	processcontractsumincrease.Queries
	processjointbidders.Queries
	processminimaldumping.Queries
	processpartnershipintensity.Queries
	processriskindicator.Queries
	processsuperdumping.Queries
	processsuspiciouscontracts.Queries
	contractrepo.Queries
	serviceconfigrepo.Queries
	rnurepo.Queries
	syncpipelinerepo.Queries
	unloadexcelbootstrap.Queries
	cleanupexportobjects.Queries
	scheduledrunrepo.Queries
	operationsQueries
	DeleteExpiredCacheBatch(context.Context, int32) (int64, error)
}

// Notifier delivers operational alerts to the people running the system.
type Notifier interface {
	Notify(ctx context.Context, text string) error
}

type Dependencies struct {
	TxSource     TxSource
	Queries      Queries
	QueriesForTx func(pgx.Tx) Queries
	WorkerID     string
	Pool         *pgxpool.Pool
	Notifier     Notifier
	// ScheduledAt is the occurrence the handler is running for.
	ScheduledAt time.Time
}

type Handler func(context.Context, *config.Config, Dependencies) error

// NightlyStep makes a job a step of the nightly analysis pipeline. Steps have
// no schedule of their own: each starts once the steps it follows are finished.
type NightlyStep struct {
	// After lists steps that must reach a terminal status first.
	After []string
	// Weekday restricts the step to nights that start on that weekday.
	Weekday *time.Weekday
	// SkipUnchanged lets the step be skipped when nothing it reads has changed
	// since its last result. Only stateless full recalculations qualify.
	SkipUnchanged bool
}

type Job struct {
	Name    string
	Config  config.JobConfig
	Handler Handler
	// Queue selects the concurrency lane.
	Queue string
	// Nightly is set for steps of the nightly analysis pipeline.
	Nightly *NightlyStep
	// CatchUp bounds how late an occurrence missed during downtime may still
	// run. Older occurrences are recorded as missed instead.
	CatchUp time.Duration
}

func All(cfg *config.Config) []Job {
	jobs := maintenanceJobs(cfg)
	jobs = append(jobs, analysisJobs(cfg)...)
	jobs = append(jobs, workflowJobs(cfg)...)
	return append(jobs, operationsJobs(cfg)...)
}

func Find(cfg *config.Config, name string) (Job, error) {
	for _, job := range All(cfg) {
		if job.Name == name {
			return job, nil
		}
	}

	return Job{}, fmt.Errorf("unknown cron job %q", name)
}

func cleanupExpiredCache(ctx context.Context, _ *config.Config, deps Dependencies) error {
	genericDeleted, err := cleanupExpiredRows(ctx, deps.Queries.DeleteExpiredCacheBatch)
	if err != nil {
		return fmt.Errorf("cleanup generic cache: %w", err)
	}

	logger.Info(ctx, "Expired cache cleanup completed",
		slog.Int64("generic_deleted", genericDeleted))
	return nil
}

func cleanupExpiredRows(
	ctx context.Context,
	deleteBatch func(context.Context, int32) (int64, error),
) (int64, error) {
	var totalDeleted int64
	for {
		deleted, err := deleteBatch(ctx, expiredCacheCleanupBatchSize)
		if err != nil {
			return 0, err
		}

		totalDeleted += deleted
		if deleted < expiredCacheCleanupBatchSize {
			return totalDeleted, nil
		}
	}
}

func enqueueIncrementalContractSync(
	ctx context.Context,
	_ *config.Config,
	deps Dependencies,
) error {
	configRepository := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(deps.Queries))
	contractService := contractservice.NewContractService(
		contractrepo.NewRepository(
			deps.Queries,
			deps.TxSource,
			func(tx pgx.Tx) contractrepo.Queries { return deps.QueriesForTx(tx) },
		),
		configRepository,
	)
	svc := syncpipelineservice.NewService(
		configRepository,
		contractService,
		syncpipelinerepo.NewRepository(
			deps.TxSource,
			deps.Queries,
			func(tx pgx.Tx) syncpipelinerepo.Queries { return deps.QueriesForTx(tx) },
		),
		contractService,
	)

	chunks, err := svc.EnqueueIncremental(ctx)
	if err != nil {
		return fmt.Errorf("enqueue incremental contract sync: %w", err)
	}

	logger.Info(ctx, "Incremental contract sync enqueued", slog.Int("chunks", chunks))
	return nil
}
