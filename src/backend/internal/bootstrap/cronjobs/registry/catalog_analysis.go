package registry

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/config"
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
	"github.com/jackc/pgx/v5"
)

func analysisJobs(cfg *config.Config) []Job {
	return []Job{
		{Name: "process_anomalous_prices", Config: cfg.Cron.Jobs.ProcessAnomalousPrices, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processanomalousprices.RunProcessAnomalousPricesCron(ctx, cfg, deps.TxSource, deps.Queries, func(tx pgx.Tx) processanomalousprices.Queries { return deps.QueriesForTx(tx) })
		}},
		{Name: "process_contract_diff", Config: cfg.Cron.Jobs.ProcessContractDiff, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processcontractsumincrease.RunContractDiffCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_contract_fragmentation", Config: cfg.Cron.Jobs.ProcessContractFragmentation, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processcontractfragmentation.RunContractFragmentationCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_dumping_contracts", Config: cfg.Cron.Jobs.ProcessDumpingContracts, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processsuperdumping.RunProcessDumpingContractsCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_frequent_cobidders_pairs", Config: cfg.Cron.Jobs.ProcessFrequentCobiddersPairs, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processjointbidders.RunProcessFrequentCobiddersPairsCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_frequent_cobidders_triples", Config: cfg.Cron.Jobs.ProcessFrequentCobiddersTriples, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processjointbidders.RunProcessFrequentCobiddersTriplesCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_minimal_dumping_contracts", Config: cfg.Cron.Jobs.ProcessMinimalDumpingContracts, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processminimaldumping.RunProcessMinimalDumpingContractsCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_pairs", Config: cfg.Cron.Jobs.ProcessPairs, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processpartnershipintensity.RunProcessPairsCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_problematic_contracts", Config: cfg.Cron.Jobs.ProcessProblematicContracts, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processacceleratedpayments.RunProblematicContractsCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_suspicious_contracts", Config: cfg.Cron.Jobs.ProcessSuspiciousContracts, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processsuspiciouscontracts.RunProcessSuspiciousContractsCron(ctx, cfg, deps.TxSource, deps.Queries, func(tx pgx.Tx) processsuspiciouscontracts.Queries { return deps.QueriesForTx(tx) }, deps.E2ELifecycleManager)
		}},
		{Name: "process_risk_indicators", Config: cfg.Cron.Jobs.ProcessRiskIndicators, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processriskindicators.RunProcessRiskIndicatorsCron(ctx, cfg, deps.Queries)
		}},
	}
}
