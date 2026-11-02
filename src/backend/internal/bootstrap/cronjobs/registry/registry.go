package registry

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	syncpipelinerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const expiredCacheCleanupBatchSize = 5000

// Queues are the concurrency lanes. A job never waits behind another lane.
const (
	// QueueAnalysis runs the nightly analytics build.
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

// Notifier delivers operational alerts to the people running the system.
type Notifier interface {
	Notify(ctx context.Context, text string) error
}

type Dependencies struct {
	Logger   *slog.Logger
	TxSource TxSource
	Queries  *db.Queries
	WorkerID string
	Pool     *pgxpool.Pool
	Notifier Notifier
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

	deps.Logger.InfoContext(ctx, "Expired cache cleanup completed",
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
		deps.Logger,
		contractrepo.NewRepository(deps.Queries),
		configRepository,
	)
	svc := syncpipelineservice.NewService(
		deps.Logger,
		configRepository,
		contractService,
		syncpipelinerepo.NewRepository(
			deps.TxSource,
			deps.Queries,
			func(tx pgx.Tx) syncpipelinerepo.Queries { return deps.Queries.WithTx(tx) },
		),
		contractService,
	)

	chunks, err := svc.EnqueueIncremental(ctx)
	if err != nil {
		return fmt.Errorf("enqueue incremental contract sync: %w", err)
	}

	deps.Logger.InfoContext(ctx, "Incremental contract sync enqueued", slog.Int("chunks", chunks))
	return nil
}
