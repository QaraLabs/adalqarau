package registry

import (
	"context"
	"fmt"
	"log/slog"
	"sort"

	collectenstruprices "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/collect_enstru_prices"
	processacceleratedpayments "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_accelerated_payments"
	processanalytics "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_analytics"
	processanomalousprices "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_anomalous_prices"
	processcontractfragmentation "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_contract_fragmentation"
	processcontractsumincrease "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_contract_sum_increase"
	processjointbidders "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_joint_bidders"
	processminimaldumping "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_minimal_dumping"
	processpartnershipintensity "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_partnership_intensity"
	processriskindicators "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_risk_indicators"
	processsuperdumping "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_super_dumping"
	processsuspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_suspicious_contracts"
	processunloadrequests "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_unload_requests"
	"github.com/QaraLabs/adalqarau/src/backend/config"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
	unloadexcelwiring "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/wiring"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

const expiredCacheCleanupBatchSize = 5000

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type Queries interface {
	collectenstruprices.Queries
	processacceleratedpayments.Queries
	processanalytics.Queries
	processanomalousprices.Queries
	processcontractfragmentation.Queries
	processcontractsumincrease.Queries
	processjointbidders.Queries
	processminimaldumping.Queries
	processpartnershipintensity.Queries
	processriskindicators.Queries
	processsuperdumping.Queries
	processsuspiciouscontracts.Queries
	contractservice.Queries
	serviceconfigsvc.Queries
	syncpipelineservice.Queries
	unloadexcelwiring.Queries
	DeleteExpiredCacheBatch(context.Context, int32) (int64, error)
	DeleteExpiredIndicatorResponseCacheBatch(context.Context, int32) (int64, error)
}

type Dependencies struct {
	TxSource     TxSource
	Queries      Queries
	QueriesForTx func(pgx.Tx) Queries
	WorkerID     string
}

type Handler func(context.Context, *config.Config, Dependencies) error

type Job struct {
	Name    string
	Config  config.JobConfig
	Handler Handler
}

func All(cfg *config.Config) []Job {
	return []Job{
		{
			Name:    "cleanup_expired_cache",
			Config:  cfg.Cron.Jobs.CleanupExpiredCache,
			Handler: cleanupExpiredCache,
		},
		{
			Name:   "collect_enstru_prices",
			Config: cfg.Cron.Jobs.CollectEnstruPrices,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return collectenstruprices.RunCollectEnstruPricesCron(ctx, cfg, deps.Queries)
			},
		},
		{
			Name:   "process_anomalous_prices",
			Config: cfg.Cron.Jobs.ProcessAnomalousPrices,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processanomalousprices.RunProcessAnomalousPricesCron(
					ctx,
					cfg,
					deps.TxSource,
					deps.Queries,
					func(tx pgx.Tx) processanomalousprices.Queries { return deps.QueriesForTx(tx) },
				)
			},
		},
		{
			Name:   "process_contract_diff",
			Config: cfg.Cron.Jobs.ProcessContractDiff,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processcontractsumincrease.RunContractDiffCron(ctx, cfg, deps.Queries)
			},
		},
		{
			Name:   "process_contract_fragmentation",
			Config: cfg.Cron.Jobs.ProcessContractFragmentation,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processcontractfragmentation.RunContractFragmentationCron(
					ctx,
					cfg,
					deps.Queries,
				)
			},
		},
		{
			Name:   "process_dumping_contracts",
			Config: cfg.Cron.Jobs.ProcessDumpingContracts,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processsuperdumping.RunProcessDumpingContractsCron(ctx, cfg, deps.Queries)
			},
		},
		{
			Name:   "process_frequent_cobidders_pairs",
			Config: cfg.Cron.Jobs.ProcessFrequentCobiddersPairs,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processjointbidders.RunProcessFrequentCobiddersPairsCron(
					ctx,
					cfg,
					deps.Queries,
				)
			},
		},
		{
			Name:   "process_frequent_cobidders_triples",
			Config: cfg.Cron.Jobs.ProcessFrequentCobiddersTriples,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processjointbidders.RunProcessFrequentCobiddersTriplesCron(
					ctx,
					cfg,
					deps.Queries,
				)
			},
		},
		{
			Name:   "process_minimal_dumping_contracts",
			Config: cfg.Cron.Jobs.ProcessMinimalDumpingContracts,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processminimaldumping.RunProcessMinimalDumpingContractsCron(
					ctx,
					cfg,
					deps.Queries,
				)
			},
		},
		{
			Name:   "process_pairs",
			Config: cfg.Cron.Jobs.ProcessPairs,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processpartnershipintensity.RunProcessPairsCron(ctx, cfg, deps.Queries)
			},
		},
		{
			Name:   "process_problematic_contracts",
			Config: cfg.Cron.Jobs.ProcessProblematicContracts,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processacceleratedpayments.RunProblematicContractsCron(
					ctx,
					cfg,
					deps.Queries,
				)
			},
		},
		{
			Name:   "process_suspicious_contracts",
			Config: cfg.Cron.Jobs.ProcessSuspiciousContracts,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processsuspiciouscontracts.RunProcessSuspiciousContractsCron(
					ctx,
					cfg,
					deps.TxSource,
					deps.Queries,
					func(tx pgx.Tx) processsuspiciouscontracts.Queries { return deps.QueriesForTx(tx) },
				)
			},
		},
		{
			Name:   "process_risk_indicators",
			Config: cfg.Cron.Jobs.ProcessRiskIndicators,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processriskindicators.RunProcessRiskIndicatorsCron(ctx, cfg, deps.Queries)
			},
		},
		{
			Name:   "process_unload_requests",
			Config: cfg.Cron.Jobs.ProcessUnloadRequests,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processunloadrequests.RunProcessUnloadRequests(
					ctx,
					cfg,
					unloadexcelwiring.Dependencies{
						TxSource: deps.TxSource,
						Queries:  deps.Queries,
						QueriesForTx: func(tx pgx.Tx) unloadexcelwiring.Queries {
							return deps.QueriesForTx(tx)
						},
						WorkerID: deps.WorkerID,
					},
				)
			},
		},
		{
			Name:   "process_analytics",
			Config: cfg.Cron.Jobs.ProcessAnalytics,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				return processanalytics.RunProcessAnalyticsCron(
					ctx,
					cfg,
					deps.TxSource,
					deps.Queries,
					func(tx pgx.Tx) processanalytics.Queries { return deps.QueriesForTx(tx) },
				)
			},
		},
		{
			Name:    "sync_contracts",
			Config:  cfg.Cron.Jobs.SyncContracts,
			Handler: enqueueIncrementalContractSync,
		},
	}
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
	configRepository := serviceconfigsvc.NewService(deps.Queries)
	contractService := contractservice.NewContractService(
		deps.Queries,
		deps.TxSource,
		func(tx pgx.Tx) contractservice.Queries { return deps.QueriesForTx(tx) },
		configRepository,
	)
	svc := syncpipelineservice.NewService(
		configRepository,
		contractService,
		deps.TxSource,
		deps.Queries,
		func(tx pgx.Tx) syncpipelineservice.Queries { return deps.QueriesForTx(tx) },
		contractService,
	)

	chunks, err := svc.EnqueueIncremental(ctx)
	if err != nil {
		return fmt.Errorf("enqueue incremental contract sync: %w", err)
	}

	logger.Info(ctx, "Incremental contract sync enqueued", slog.Int("chunks", chunks))
	return nil
}
