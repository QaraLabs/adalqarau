package registry

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	argusbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/argus"
	buildargus "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/build_argus"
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
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	analyticsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/analytics"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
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
	if err = analyticsrepo.NewRepository(
		deps.Queries,
		deps.TxSource,
		func(tx pgx.Tx) analyticsrepo.Queries { return deps.QueriesForTx(tx) },
	).RefreshAll(ctx, businessCfg); err != nil {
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
	jobs := []Job{
		{Name: "process_anomalous_prices", Config: cfg.Cron.Jobs.ProcessAnomalousPrices, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processanomalousprices.RunProcessAnomalousPricesCron(ctx, cfg, deps.TxSource, deps.Queries, func(tx pgx.Tx) processanomalousprices.Queries { return deps.QueriesForTx(tx) })
		}},
		{Name: "process_contract_sum_increase", Config: cfg.Cron.Jobs.ProcessContractDiff, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processcontractsumincrease.RunContractDiffCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_contract_fragmentation", Config: cfg.Cron.Jobs.ProcessContractFragmentation, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processcontractfragmentation.RunContractFragmentationCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_super_dumping", Config: cfg.Cron.Jobs.ProcessDumpingContracts, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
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
		{Name: "process_minimal_dumping", Config: cfg.Cron.Jobs.ProcessMinimalDumpingContracts, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processminimaldumping.RunProcessMinimalDumpingContractsCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_partnership_intensity", Config: cfg.Cron.Jobs.ProcessPairs, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processpartnershipintensity.RunProcessPairsCron(ctx, cfg, deps.Queries)
		}},
		{Name: "process_accelerated_payments", Config: cfg.Cron.Jobs.ProcessProblematicContracts, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processacceleratedpayments.RunProblematicContractsCron(ctx, cfg, deps.Queries)
		}},
	}

	indicatorJobs := []struct {
		name      string
		config    config.JobConfig
		indicator string
	}{
		{"process_seasonal_year_end_spike", cfg.Cron.Jobs.ProcessSeasonalYearEndSpike, indicatormodel.KeySeasonalYearEndSpike},
		{"process_duplicate_plan_costs", cfg.Cron.Jobs.ProcessDuplicatePlanCosts, indicatormodel.KeyDuplicatePlanCosts},
		{"process_unit_quantity_anomalies", cfg.Cron.Jobs.ProcessUnitQuantityAnomalies, indicatormodel.KeyUnitQuantityAnomalies},
		{"process_direct_award_concentration", cfg.Cron.Jobs.ProcessDirectAwardConcentration, indicatormodel.KeyDirectAwardConcentration},
		{"process_repeated_need", cfg.Cron.Jobs.ProcessRepeatedNeed, indicatormodel.KeyRepeatedNeed},
		{"process_multi_supplier_fragmentation", cfg.Cron.Jobs.ProcessMultiSupplierFragmentation, indicatormodel.KeyMultiSupplierFragmentation},
		{"process_payment_without_act", cfg.Cron.Jobs.ProcessPaymentWithoutAct, indicatormodel.KeyPaymentWithoutAct},
		{"process_shared_supplier_contacts", cfg.Cron.Jobs.ProcessSharedSupplierContacts, indicatormodel.KeySharedSupplierContacts},
		{"process_anomalous_prepayment", cfg.Cron.Jobs.ProcessAnomalousPrepayment, indicatormodel.KeyAnomalousPrepayment},
	}
	for _, indicatorJob := range indicatorJobs {
		jobs = append(jobs, Job{
			Name:   indicatorJob.name,
			Config: indicatorJob.config,
			Handler: func(ctx context.Context, _ *config.Config, deps Dependencies) error {
				if indicatorJob.indicator == indicatormodel.KeySeasonalYearEndSpike {
					if err := refreshMarketStats(ctx, deps); err != nil {
						return err
					}
				}
				return processriskindicator.Run(
					ctx,
					indicatorJob.config,
					deps.Queries,
					indicatorJob.indicator,
				)
			},
		})
	}
	if argusbootstrap.Enabled(cfg) {
		jobs = append(jobs, Job{
			Name:   argusBuildJob,
			Config: cfg.Cron.Jobs.BuildArgus,
			Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
				client, err := argusbootstrap.Connect(cfg)
				if err != nil {
					return err
				}
				if err = buildargus.Run(
					ctx,
					cfg,
					client,
					serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(deps.Queries)),
					deps.ScheduledAt,
				); err != nil {
					return err
				}
				// The API caches indicator reads for an hour; a published
				// build replaces what routed modules show.
				reads := cache.New(postgreskv.NewClient(deps.Queries))
				for _, name := range argusCachedReads {
					reads.InvalidateIndicator(ctx, name)
				}
				return nil
			},
		})
	}
	return nightlyAnalysisSteps(append(jobs, Job{
		Name:   suspiciousContractsJob,
		Config: cfg.Cron.Jobs.ProcessSuspiciousContracts,
		Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			if err := processsuspiciouscontracts.RunProcessSuspiciousContractsCron(
				ctx,
				cfg,
				deps.TxSource,
				deps.Queries,
				func(tx pgx.Tx) processsuspiciouscontracts.Queries {
					return deps.QueriesForTx(tx)
				},
			); err != nil {
				return err
			}
			// Company projections must include the scores produced by this pass.
			return refreshRiskIndicatorAnalytics(ctx, deps)
		},
	}))
}

const (
	suspiciousContractsJob = "process_suspicious_contracts"
	anomalousPricesJob     = "process_anomalous_prices"
	collectEnstruPricesJob = "collect_enstru_prices"
	argusBuildJob          = "build_argus"
)

// argusCachedReads are the cache namespaces of the reads Argus can serve.
// Clearing one also clears the home and visualization caches.
var argusCachedReads = []string{
	argusbootstrap.ModuleSuperDumping,
	argusbootstrap.ModuleMinimalDumping,
	argusbootstrap.ModuleAcceleratedPayments,
	argusbootstrap.ModuleContractSumIncrease,
	argusbootstrap.ModulePartnershipIntensity,
	argusbootstrap.ModuleJointBidders,
}

// statefulAnalysisSteps keep their own progress between runs (cursors,
// generations, resumable windows), so an unchanged input fingerprint does not
// mean there is nothing left to do. They always run.
var statefulAnalysisSteps = map[string]bool{
	"process_joint_bidders":          true,
	"process_contract_fragmentation": true,
	suspiciousContractsJob:           true,
}

// nightlyAnalysisSteps places every analysis job in the nightly pipeline.
// Indicators are independent; scoring reads all of them and therefore waits
// for all of them. The Argus build computes in Argus from its own facts and
// writes nothing scoring reads, so scoring does not wait for it.
func nightlyAnalysisSteps(jobs []Job) []Job {
	indicators := make([]string, 0, len(jobs))
	for _, job := range jobs {
		if job.Name != suspiciousContractsJob && job.Name != argusBuildJob {
			indicators = append(indicators, job.Name)
		}
	}
	for index := range jobs {
		step := &NightlyStep{SkipUnchanged: !statefulAnalysisSteps[jobs[index].Name]}
		switch jobs[index].Name {
		case suspiciousContractsJob:
			step.After = indicators
		case anomalousPricesJob, argusBuildJob:
			// Both compare against the reference prices collected that night.
			step.After = []string{collectEnstruPricesJob}
		}
		jobs[index].Queue = QueueAnalysis
		jobs[index].Nightly = step
	}
	return jobs
}
