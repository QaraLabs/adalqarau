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
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

const expiredCacheCleanupBatchSize = 5000

type Handler func(context.Context, *config.Config, *pgxpool.Pool) error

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
			Name:    "collect_enstru_prices",
			Config:  cfg.Cron.Jobs.CollectEnstruPrices,
			Handler: collectenstruprices.RunCollectEnstruPricesCron,
		},
		{
			Name:    "process_anomalous_prices",
			Config:  cfg.Cron.Jobs.ProcessAnomalousPrices,
			Handler: processanomalousprices.RunProcessAnomalousPricesCron,
		},
		{
			Name:    "process_contract_diff",
			Config:  cfg.Cron.Jobs.ProcessContractDiff,
			Handler: processcontractsumincrease.RunContractDiffCron,
		},
		{
			Name:    "process_contract_fragmentation",
			Config:  cfg.Cron.Jobs.ProcessContractFragmentation,
			Handler: processcontractfragmentation.RunContractFragmentationCron,
		},
		{
			Name:    "process_dumping_contracts",
			Config:  cfg.Cron.Jobs.ProcessDumpingContracts,
			Handler: processsuperdumping.RunProcessDumpingContractsCron,
		},
		{
			Name:    "process_frequent_cobidders_pairs",
			Config:  cfg.Cron.Jobs.ProcessFrequentCobiddersPairs,
			Handler: processjointbidders.RunProcessFrequentCobiddersPairsCron,
		},
		{
			Name:    "process_frequent_cobidders_triples",
			Config:  cfg.Cron.Jobs.ProcessFrequentCobiddersTriples,
			Handler: processjointbidders.RunProcessFrequentCobiddersTriplesCron,
		},
		{
			Name:    "process_minimal_dumping_contracts",
			Config:  cfg.Cron.Jobs.ProcessMinimalDumpingContracts,
			Handler: processminimaldumping.RunProcessMinimalDumpingContractsCron,
		},
		{
			Name:    "process_pairs",
			Config:  cfg.Cron.Jobs.ProcessPairs,
			Handler: processpartnershipintensity.RunProcessPairsCron,
		},
		{
			Name:    "process_problematic_contracts",
			Config:  cfg.Cron.Jobs.ProcessProblematicContracts,
			Handler: processacceleratedpayments.RunProblematicContractsCron,
		},
		{
			Name:    "process_suspicious_contracts",
			Config:  cfg.Cron.Jobs.ProcessSuspiciousContracts,
			Handler: processsuspiciouscontracts.RunProcessSuspiciousContractsCron,
		},
		{
			Name:    "process_risk_indicators",
			Config:  cfg.Cron.Jobs.ProcessRiskIndicators,
			Handler: processriskindicators.RunProcessRiskIndicatorsCron,
		},
		{
			Name:    "process_unload_requests",
			Config:  cfg.Cron.Jobs.ProcessUnloadRequests,
			Handler: processunloadrequests.RunProcessUnloadRequests,
		},
		{
			Name:    "process_analytics",
			Config:  cfg.Cron.Jobs.ProcessAnalytics,
			Handler: processanalytics.RunProcessAnalyticsCron,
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

func cleanupExpiredCache(ctx context.Context, _ *config.Config, pool *pgxpool.Pool) error {
	genericDeleted, err := cleanupExpiredRows(
		ctx,
		pool,
		`DELETE FROM cache
WHERE ctid IN (
    SELECT ctid
    FROM cache
    WHERE expires_at < NOW()
    ORDER BY expires_at
    LIMIT $1
)`,
	)
	if err != nil {
		return fmt.Errorf("cleanup generic cache: %w", err)
	}

	indicatorDeleted, err := cleanupExpiredRows(
		ctx,
		pool,
		`DELETE FROM indicator_response_cache
WHERE ctid IN (
    SELECT ctid
    FROM indicator_response_cache
    WHERE expires_at < NOW()
    ORDER BY expires_at
    LIMIT $1
)`,
	)
	if err != nil {
		return fmt.Errorf("cleanup indicator response cache: %w", err)
	}

	logger.Info(ctx, "Expired cache cleanup completed",
		slog.Int64("generic_deleted", genericDeleted),
		slog.Int64("indicator_deleted", indicatorDeleted))
	return nil
}

func cleanupExpiredRows(ctx context.Context, pool *pgxpool.Pool, query string) (int64, error) {
	var totalDeleted int64
	for {
		tag, err := pool.Exec(ctx, query, expiredCacheCleanupBatchSize)
		if err != nil {
			return 0, err
		}

		deleted := tag.RowsAffected()
		totalDeleted += deleted
		if deleted < expiredCacheCleanupBatchSize {
			return totalDeleted, nil
		}
	}
}

func enqueueIncrementalContractSync(
	ctx context.Context,
	_ *config.Config,
	pool *pgxpool.Pool,
) error {
	configRepository := serviceconfigsvc.NewService(pool)
	contractService := contractservice.NewContractService(pool, configRepository)
	svc := syncpipelineservice.NewService(
		configRepository,
		contractService,
		pool,
		db.New(pool),
		contractService,
	)

	chunks, err := svc.EnqueueIncremental(ctx)
	if err != nil {
		return fmt.Errorf("enqueue incremental contract sync: %w", err)
	}

	logger.Info(ctx, "Incremental contract sync enqueued", slog.Int("chunks", chunks))
	return nil
}
