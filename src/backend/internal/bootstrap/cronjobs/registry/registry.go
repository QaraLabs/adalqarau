package registry

import (
	"context"
	"fmt"
	"log/slog"
	"sort"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	collectenstruprices "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/collect_enstru_prices"
	processacceleratedpayments "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_accelerated_payments"
	processanomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_anomalous_prices"
	processcontractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_contract_fragmentation"
	processcontractsumincrease "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_contract_sum_increase"
	processjointbidders "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_joint_bidders"
	processminimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_minimal_dumping"
	processpartnershipintensity "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_partnership_intensity"
	processriskindicators "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_risk_indicators"
	processsuperdumping "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_super_dumping"
	processsuspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_suspicious_contracts"
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	analyticsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/analytics"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	syncpipelinerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/e2elifecycle"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const expiredCacheCleanupBatchSize = 5000

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type Queries interface {
	collectenstruprices.Queries
	processacceleratedpayments.Queries
	analyticsrepo.Queries
	processanomalousprices.Queries
	processcontractfragmentation.Queries
	processcontractsumincrease.Queries
	processjointbidders.Queries
	processminimaldumping.Queries
	processpartnershipintensity.Queries
	processriskindicators.Queries
	processsuperdumping.Queries
	processsuspiciouscontracts.Queries
	contractrepo.Queries
	serviceconfigrepo.Queries
	syncpipelinerepo.Queries
	unloadexcelbootstrap.Queries
	DeleteExpiredCacheBatch(context.Context, int32) (int64, error)
	DeleteExpiredIndicatorResponseCacheBatch(context.Context, int32) (int64, error)
}

type Dependencies struct {
	TxSource            TxSource
	Queries             Queries
	QueriesForTx        func(pgx.Tx) Queries
	WorkerID            string
	Pool                *pgxpool.Pool
	E2ELifecyclePool    *pgxpool.Pool
	E2EQueriesForConn   e2elifecycle.QueriesForConn
	E2ELifecycleManager *e2elifecycle.Manager
}

type Handler func(context.Context, *config.Config, Dependencies) error

type Job struct {
	Name    string
	Config  config.JobConfig
	Handler Handler
}

func All(cfg *config.Config) []Job {
	jobs := maintenanceJobs(cfg)
	jobs = append(jobs, analysisJobs(cfg)...)
	return append(jobs, workflowJobs(cfg)...)
}

func Find(cfg *config.Config, name string) (Job, error) {
	for _, job := range All(cfg) {
		if job.Name == name {
			return job, nil
		}
	}

	return Job{}, fmt.Errorf("unknown cron job %q", name)
}

func Names(cfg *config.Config) []string {
	jobs := All(cfg)
	names := make([]string, 0, len(jobs))
	for _, job := range jobs {
		names = append(names, job.Name)
	}
	sort.Strings(names)
	return names
}

func cleanupExpiredCache(ctx context.Context, _ *config.Config, deps Dependencies) error {
	genericDeleted, err := cleanupExpiredRows(ctx, deps.Queries.DeleteExpiredCacheBatch)
	if err != nil {
		return fmt.Errorf("cleanup generic cache: %w", err)
	}

	indicatorDeleted, err := cleanupExpiredRows(
		ctx,
		deps.Queries.DeleteExpiredIndicatorResponseCacheBatch,
	)
	if err != nil {
		return fmt.Errorf("cleanup indicator response cache: %w", err)
	}

	logger.Info(ctx, "Expired cache cleanup completed",
		slog.Int64("generic_deleted", genericDeleted),
		slog.Int64("indicator_deleted", indicatorDeleted))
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
