package internal

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/cmd/cronjobs/cache_warmup"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/collect_enstru_prices"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/fill_enstru_price_gaps"
	process_problematic_contracts "github.com/DACA-Project/daca-api/cmd/cronjobs/process_accelerated_payments"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_anomalous_prices"
	process_contract_fragmentation "github.com/DACA-Project/daca-api/cmd/cronjobs/process_contract_fragmentation"
	process_contract_diff "github.com/DACA-Project/daca-api/cmd/cronjobs/process_contract_sum_increase"
	process_frequent_cobidders "github.com/DACA-Project/daca-api/cmd/cronjobs/process_joint_bidders"
	process_minimal_dumping_contracts "github.com/DACA-Project/daca-api/cmd/cronjobs/process_minimal_dumping"
	process_pairs "github.com/DACA-Project/daca-api/cmd/cronjobs/process_partnership_intensity"
	process_dumping_contracts "github.com/DACA-Project/daca-api/cmd/cronjobs/process_super_dumping"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_unload_requests"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/refresh_analytics_cache"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/resync_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/sync_contracts"
	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const telegramBotSleepInterval = 30 * time.Second

// JobDefinition defines a cron job with its handler and configuration.
type JobDefinition struct {
	Name    string
	Handler func(ctx context.Context, cfg *config.Config, pool database.DBPool)
	Config  config.JobConfig
}

// DefineAllJobs returns all job definitions.
func DefineAllJobs(cfg *config.Config) []JobDefinition {
	return append(defineCoreJobs(cfg), defineSupportJobs(cfg)...)
}

func defineCoreJobs(cfg *config.Config) []JobDefinition {
	return []JobDefinition{
		{
			Name:    "sync_contracts",
			Handler: sync_contracts.RunSyncContractsCron,
			Config:  cfg.Cron.Jobs.SyncContracts,
		},
		{
			Name:    "resync_contracts",
			Handler: resync_contracts.RunResyncContractsCron,
			Config:  cfg.Cron.Jobs.ResyncContracts,
		},
		{
			Name:    "process_contract_diff",
			Handler: process_contract_diff.RunContractDiffCron,
			Config:  cfg.Cron.Jobs.ProcessContractDiff,
		},
		{
			Name:    "process_contract_fragmentation",
			Handler: process_contract_fragmentation.RunContractFragmentationCron,
			Config:  cfg.Cron.Jobs.ProcessContractFragmentation,
		},
		{
			Name:    "process_pairs",
			Handler: process_pairs.RunProcessPairsCron,
			Config:  cfg.Cron.Jobs.ProcessPairs,
		},
		{
			Name:    "process_problematic_contracts",
			Handler: process_problematic_contracts.RunProblematicContractsCron,
			Config:  cfg.Cron.Jobs.ProcessProblematicContracts,
		},
		{
			Name:    "process_dumping_contracts",
			Handler: process_dumping_contracts.RunProcessDumpingContractsCron,
			Config:  cfg.Cron.Jobs.ProcessDumpingContracts,
		},
		{
			Name:    "process_minimal_dumping_contracts",
			Handler: process_minimal_dumping_contracts.RunProcessMinimalDumpingContractsCron,
			Config:  cfg.Cron.Jobs.ProcessMinimalDumpingContracts,
		},
	}
}

func defineSupportJobs(cfg *config.Config) []JobDefinition {
	return []JobDefinition{
		{
			Name:    "process_frequent_cobidders",
			Handler: process_frequent_cobidders.RunProcessFrequentCobiddersCron,
			Config:  cfg.Cron.Jobs.ProcessFrequentCobidders,
		},
		{
			Name:    "collect_enstru_prices",
			Handler: collect_enstru_prices.RunCollectEnstruPricesCron,
			Config:  cfg.Cron.Jobs.CollectEnstruPrices,
		},
		{
			Name:    "fill_enstru_price_gaps",
			Handler: fill_enstru_price_gaps.RunFillEnstruPriceGapsCron,
			Config:  cfg.Cron.Jobs.FillEnstruPriceGaps,
		},
		{
			Name:    "process_anomalous_prices",
			Handler: process_anomalous_prices.RunProcessAnomalousPricesCron,
			Config:  cfg.Cron.Jobs.ProcessAnomalousPrices,
		},
		{
			Name:    "process_unload_requests",
			Handler: process_unload_requests.RunProcessUnloadRequests,
			Config:  cfg.Cron.Jobs.ProcessUnloadRequests,
		},
		{
			Name:    "refresh_analytics_cache",
			Handler: refresh_analytics_cache.RunRefreshAnalyticsCacheCron,
			Config:  cfg.Cron.Jobs.RefreshAnalyticsCache,
		},
		{
			Name:    "cache_warmup",
			Handler: cache_warmup.RunCacheWarmupCron,
			Config:  cfg.Cron.Jobs.CacheWarmup,
		},
		{
			Name:    "telegram_bot",
			Handler: runTelegramBot,
			Config:  cfg.Cron.Jobs.TelegramBot,
		},
	}
}

// runTelegramBot runs the Telegram bot as a long-running process.
func runTelegramBot(ctx context.Context, _ *config.Config, _ database.DBPool) {
	logger.Info(ctx, "Starting Telegram bot runner as a job")

	for {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "Telegram bot shutting down")
			return
		case <-time.After(telegramBotSleepInterval):
			logger.Debug(ctx, "Telegram bot is running...")
		}
	}
}
