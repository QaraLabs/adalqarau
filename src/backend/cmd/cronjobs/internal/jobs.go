package internal

import (
	"context"

	"github.com/DACA-Project/daca/src/backend/cmd/cronjobs/collect_enstru_prices"
	process_problematic_contracts "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_accelerated_payments"
	"github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_analytics"
	"github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_anomalous_prices"
	process_contract_fragmentation "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_contract_fragmentation"
	process_contract_diff "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_contract_sum_increase"
	process_frequent_cobidders "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_joint_bidders"
	process_minimal_dumping_contracts "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_minimal_dumping"
	process_pairs "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_partnership_intensity"
	process_dumping_contracts "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_super_dumping"
	process_suspicious_contracts "github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_suspicious_contracts"
	"github.com/DACA-Project/daca/src/backend/cmd/cronjobs/process_unload_requests"
	"github.com/DACA-Project/daca/src/backend/config"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
)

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
			Name:    "process_analytics",
			Handler: process_analytics.RunProcessAnalyticsCron,
			Config:  cfg.Cron.Jobs.ProcessAnalytics,
		},
		{
			Name:    "process_suspicious_contracts",
			Handler: process_suspicious_contracts.RunProcessSuspiciousContractsCron,
			Config:  cfg.Cron.Jobs.ProcessSuspiciousContracts,
		},
	}
}
