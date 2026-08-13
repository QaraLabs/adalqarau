package registry

import (
	"context"
	"fmt"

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
	analyticsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/analytics"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	analyticssvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/analytics"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

func runPublishedThenAnalytics(
	publish func() (bool, error),
	refreshAnalytics func() error,
	markAnalyticsComplete func() error,
) error {
	published, err := publish()
	if err != nil || !published {
		return err
	}
	if err = refreshAnalytics(); err != nil {
		return err
	}
	return markAnalyticsComplete()
}

func runThenAnalytics(process, refreshAnalytics func() error) error {
	if err := process(); err != nil {
		return err
	}
	return refreshAnalytics()
}

func requireJointBiddersAnalyticsRefreshEnabled(cfg *config.Config) error {
	if !cfg.JointBiddersAnalyticsRefreshEnabled {
		return fmt.Errorf("joint-bidder analytics refresh pipeline disabled")
	}
	return nil
}

func refreshJointBiddersAnalytics(ctx context.Context, cfg *config.Config, deps Dependencies) error {
	const op = "registry.refreshJointBiddersAnalytics"
	if err := requireJointBiddersAnalyticsRefreshEnabled(cfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return refreshAnalytics(ctx, cfg, deps)
}

func refreshAnalytics(ctx context.Context, cfg *config.Config, deps Dependencies) error {
	const op = "registry.refreshAnalytics"

	businessCfg, err := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(deps.Queries)).GetBusinessConfig(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to load business config, using defaults", "op", op, logger.WithError(err))
	}
	if err = analyticssvc.NewService(analyticsrepo.NewRepository(
		deps.Queries,
		deps.TxSource,
		func(tx pgx.Tx) analyticsrepo.Queries { return deps.QueriesForTx(tx) },
	)).RefreshAll(ctx, businessCfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func refreshRiskIndicatorAnalytics(ctx context.Context, deps Dependencies) error {
	const op = "registry.refreshRiskIndicatorAnalytics"

	if err := analyticsrepo.NewRepository(
		deps.Queries,
		deps.TxSource,
		func(tx pgx.Tx) analyticsrepo.Queries { return deps.QueriesForTx(tx) },
	).RefreshRiskIndicators(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func refreshMarketStats(ctx context.Context, deps Dependencies) error {
	const op = "registry.refreshMarketStats"

	businessCfg, err := serviceconfigsvc.NewService(
		serviceconfigrepo.NewRepository(deps.Queries),
	).GetBusinessConfig(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to load business config, using defaults", "op", op, logger.WithError(err))
	}
	if err = analyticsrepo.NewRepository(
		deps.Queries,
		deps.TxSource,
		func(tx pgx.Tx) analyticsrepo.Queries { return deps.QueriesForTx(tx) },
	).RefreshMarketStats(ctx, businessCfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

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
		{Name: "process_joint_bidders", Config: cfg.Cron.Jobs.ProcessJointBidders, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return runPublishedThenAnalytics(
				func() (bool, error) {
					return processjointbidders.Run(ctx, cfg, deps.Queries)
				},
				func() error { return refreshJointBiddersAnalytics(ctx, cfg, deps) },
				func() error {
					_, err := deps.Queries.MarkJointBiddersAnalyticsCompleted(ctx)
					return err
				},
			)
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
			if err := refreshMarketStats(ctx, deps); err != nil {
				return err
			}
			return runThenAnalytics(
				func() error { return processriskindicators.RunProcessRiskIndicatorsCron(ctx, cfg, deps.Queries) },
				func() error { return refreshRiskIndicatorAnalytics(ctx, deps) },
			)
		}},
	}
}
