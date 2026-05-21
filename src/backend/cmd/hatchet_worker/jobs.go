package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	collectenstruprices "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/collect_enstru_prices"
	processproblematiccontracts "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_accelerated_payments"
	processanalytics "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_analytics"
	processcontractfragmentation "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_contract_fragmentation"
	processcontractdiff "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_contract_sum_increase"
	processfrequentcobidders "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_joint_bidders"
	processminimaldumping "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_minimal_dumping"
	processpairs "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_partnership_intensity"
	processdumpingcontracts "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_super_dumping"
	processsuspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/config"
	appsynccontracts "github.com/QaraLabs/adalqarau/src/backend/internal/app/sync_contracts"
	anomalouspricesrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	customersupplierrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/customer_supplier"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	processanomalouspricesservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	crontelemetry "github.com/QaraLabs/adalqarau/src/backend/internal/tools/cron"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/google/uuid"
	"github.com/hatchet-dev/hatchet/pkg/client/types"
	hatchet "github.com/hatchet-dev/hatchet/sdks/go"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	hatchetRetryFactor          = 2
	defaultRetryDelay           = 30 * time.Second
	cleanupTimeout              = 5 * time.Second
	manualTaskTimeout           = 2 * time.Hour
	manualRegionBackfillRetries = 1
)

type jobResult struct {
	Status     string `json:"status"`
	RetryCount int    `json:"retry_count"`
	FinishedAt string `json:"finished_at"`
}

type anomalousPricesYearInput struct {
	Year int `json:"year"`
}

type regionBackfillInput struct {
	BatchSize int `json:"batch_size"`
}

type regionBackfillResult struct {
	Status     string `json:"status"`
	RetryCount int    `json:"retry_count"`
	FinishedAt string `json:"finished_at"`
	Scanned    int64  `json:"scanned"`
	Resolved   int64  `json:"resolved"`
	Updated    int64  `json:"updated"`
	Unresolved int64  `json:"unresolved"`
}

type jobRuntimeConfig struct {
	Enabled       bool
	Schedule      string
	RetryAttempts int
	RetryDelay    string
	Singleton     bool
	Timeout       string
}

type jobSpec struct {
	Name        string
	Description string
	Config      jobRuntimeConfig
	Run         func(context.Context) error
}

func buildWorkflows(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
	client *hatchet.Client,
) ([]hatchet.WorkflowBase, error) {
	telemetry := crontelemetry.NewJobTelemetryManager(pool)
	specs := buildJobSpecs(cfg, pool)
	anomalousWorkflows, err := buildAnomalousPricesWorkflows(cfg, pool, client)
	if err != nil {
		return nil, err
	}
	manualWorkflows := buildManualWorkflows(pool, client)
	workflows := make([]hatchet.WorkflowBase, 0, len(specs)+len(anomalousWorkflows)+len(manualWorkflows))
	workflows = append(workflows, anomalousWorkflows...)
	workflows = append(workflows, manualWorkflows...)
	for _, spec := range specs {
		if !spec.Config.Enabled {
			logger.Info(ctx, "Hatchet workflow disabled", slog.String("workflow", spec.Name))
			continue
		}

		workflow, err := newCronTask(pool, client, telemetry, spec)
		if err != nil {
			return nil, fmt.Errorf("create workflow %s: %w", spec.Name, err)
		}

		workflows = append(workflows, workflow)
	}

	return workflows, nil
}

func buildJobSpecs(cfg *config.Config, pool *pgxpool.Pool) []jobSpec {
	specs := buildCoreIndicatorJobSpecs(cfg, pool)
	specs = append(specs, buildSecondaryIndicatorJobSpecs(cfg, pool)...)
	specs = append(specs, buildMaintenanceJobSpecs(cfg, pool)...)
	specs = append(specs, buildSyncJobSpec(cfg, pool))
	return specs
}

func buildCoreIndicatorJobSpecs(cfg *config.Config, pool *pgxpool.Pool) []jobSpec {
	return []jobSpec{
		{
			Name:        "process_contract_diff",
			Description: "Process contract sum increase indicators",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessContractDiff.Enabled,
				cfg.Cron.Jobs.ProcessContractDiff.Schedule,
				cfg.Cron.Jobs.ProcessContractDiff.RetryAttempts,
				cfg.Cron.Jobs.ProcessContractDiff.RetryDelay,
				cfg.Cron.Jobs.ProcessContractDiff.Singleton,
				cfg.Cron.Jobs.ProcessContractDiff.Timeout,
			),
			Run: func(runCtx context.Context) error { return processcontractdiff.RunContractDiffCron(runCtx, cfg, pool) },
		},
		{
			Name:        "process_contract_fragmentation",
			Description: "Process contract fragmentation indicators",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessContractFragmentation.Enabled,
				cfg.Cron.Jobs.ProcessContractFragmentation.Schedule,
				cfg.Cron.Jobs.ProcessContractFragmentation.RetryAttempts,
				cfg.Cron.Jobs.ProcessContractFragmentation.RetryDelay,
				cfg.Cron.Jobs.ProcessContractFragmentation.Singleton,
				cfg.Cron.Jobs.ProcessContractFragmentation.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return processcontractfragmentation.RunContractFragmentationCron(runCtx, cfg, pool)
			},
		},
		{
			Name:        "process_pairs",
			Description: "Process partnership intensity indicators",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessPairs.Enabled,
				cfg.Cron.Jobs.ProcessPairs.Schedule,
				cfg.Cron.Jobs.ProcessPairs.RetryAttempts,
				cfg.Cron.Jobs.ProcessPairs.RetryDelay,
				cfg.Cron.Jobs.ProcessPairs.Singleton,
				cfg.Cron.Jobs.ProcessPairs.Timeout,
			),
			Run: func(runCtx context.Context) error { return processpairs.RunProcessPairsCron(runCtx, cfg, pool) },
		},
		{
			Name:        "process_problematic_contracts",
			Description: "Process accelerated payments indicators",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessProblematicContracts.Enabled,
				cfg.Cron.Jobs.ProcessProblematicContracts.Schedule,
				cfg.Cron.Jobs.ProcessProblematicContracts.RetryAttempts,
				cfg.Cron.Jobs.ProcessProblematicContracts.RetryDelay,
				cfg.Cron.Jobs.ProcessProblematicContracts.Singleton,
				cfg.Cron.Jobs.ProcessProblematicContracts.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return processproblematiccontracts.RunProblematicContractsCron(runCtx, cfg, pool)
			},
		},
	}
}

func buildSecondaryIndicatorJobSpecs(cfg *config.Config, pool *pgxpool.Pool) []jobSpec {
	return []jobSpec{
		{
			Name:        "process_dumping_contracts",
			Description: "Process super dumping indicators",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessDumpingContracts.Enabled,
				cfg.Cron.Jobs.ProcessDumpingContracts.Schedule,
				cfg.Cron.Jobs.ProcessDumpingContracts.RetryAttempts,
				cfg.Cron.Jobs.ProcessDumpingContracts.RetryDelay,
				cfg.Cron.Jobs.ProcessDumpingContracts.Singleton,
				cfg.Cron.Jobs.ProcessDumpingContracts.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return processdumpingcontracts.RunProcessDumpingContractsCron(runCtx, cfg, pool)
			},
		},
		{
			Name:        "process_minimal_dumping_contracts",
			Description: "Process minimal dumping indicators",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Enabled,
				cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Schedule,
				cfg.Cron.Jobs.ProcessMinimalDumpingContracts.RetryAttempts,
				cfg.Cron.Jobs.ProcessMinimalDumpingContracts.RetryDelay,
				cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Singleton,
				cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return processminimaldumping.RunProcessMinimalDumpingContractsCron(
					runCtx,
					cfg,
					pool,
				)
			},
		},
		{
			Name:        "process_frequent_cobidders",
			Description: "Process frequent cobidders indicators",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessFrequentCobidders.Enabled,
				cfg.Cron.Jobs.ProcessFrequentCobidders.Schedule,
				cfg.Cron.Jobs.ProcessFrequentCobidders.RetryAttempts,
				cfg.Cron.Jobs.ProcessFrequentCobidders.RetryDelay,
				cfg.Cron.Jobs.ProcessFrequentCobidders.Singleton,
				cfg.Cron.Jobs.ProcessFrequentCobidders.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return processfrequentcobidders.RunProcessFrequentCobiddersCron(runCtx, cfg, pool)
			},
		},
		{
			Name:        "collect_enstru_prices",
			Description: "Collect ENSTRU prices",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.CollectEnstruPrices.Enabled,
				cfg.Cron.Jobs.CollectEnstruPrices.Schedule,
				cfg.Cron.Jobs.CollectEnstruPrices.RetryAttempts,
				cfg.Cron.Jobs.CollectEnstruPrices.RetryDelay,
				cfg.Cron.Jobs.CollectEnstruPrices.Singleton,
				cfg.Cron.Jobs.CollectEnstruPrices.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return collectenstruprices.RunCollectEnstruPricesCron(runCtx, cfg, pool)
			},
		},
	}
}

func buildAnomalousPricesWorkflows(
	cfg *config.Config,
	pool *pgxpool.Pool,
	client *hatchet.Client,
) ([]hatchet.WorkflowBase, error) {
	jobCfg := cfg.Cron.Jobs.ProcessAnomalousPrices
	if !jobCfg.Enabled {
		return nil, nil
	}

	timeout, err := time.ParseDuration(jobCfg.Timeout)
	if err != nil {
		return nil, fmt.Errorf("parse anomalous timeout: %w", err)
	}

	retryDelay := defaultRetryDelay
	if jobCfg.RetryDelay != "" {
		retryDelay, err = time.ParseDuration(jobCfg.RetryDelay)
		if err != nil {
			return nil, fmt.Errorf("parse anomalous retry delay: %w", err)
		}
	}

	yearTask := client.NewStandaloneTask(
		"process_anomalous_prices_year",
		func(ctx hatchet.Context, input anomalousPricesYearInput) (*jobResult, error) {
			if input.Year == 0 {
				return nil, errors.New("year is required")
			}

			taskCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			configRepo := serviceconfigrepo.NewRepository(pool)
			customerSupplierRepo := customersupplierrepo.NewCustomerSupplierRepository(pool)
			repo := anomalouspricesrepo.NewRepository(pool)
			svc := processanomalouspricesservice.NewService(
				repo,
				configRepo,
				customerSupplierRepo,
				nil,
				nil,
			)

			if runErr := svc.ProcessAnomalousPricesForYear(taskCtx, &input.Year); runErr != nil {
				return nil, runErr
			}

			return &jobResult{
				Status:     "ok",
				RetryCount: ctx.RetryCount(),
				FinishedAt: time.Now().UTC().Format(time.RFC3339),
			}, nil
		},
		hatchet.WithWorkflowDescription("Process anomalous prices for a single year"),
		hatchet.WithRetries(jobCfg.RetryAttempts),
		hatchet.WithRetryBackoff(hatchetRetryFactor, max(int(retryDelay.Seconds()), 1)),
		hatchet.WithScheduleTimeout(timeout),
		hatchet.WithExecutionTimeout(timeout),
	)

	dispatcher := client.NewStandaloneTask(
		"process_anomalous_prices",
		func(ctx hatchet.Context, _ struct{}) (*jobResult, error) {
			taskCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			repo := anomalouspricesrepo.NewRepository(pool)
			years, yearsErr := repo.ListAnomalousPricesYears(taskCtx)
			if yearsErr != nil {
				return nil, yearsErr
			}

			dispatched := 0
			for _, year := range years {
				if _, runErr := yearTask.RunNoWait(
					taskCtx,
					anomalousPricesYearInput{Year: year},
				); runErr != nil {
					return nil, runErr
				}
				dispatched++
			}

			return &jobResult{
				Status:     fmt.Sprintf("dispatched_%d", dispatched),
				RetryCount: ctx.RetryCount(),
				FinishedAt: time.Now().UTC().Format(time.RFC3339),
			}, nil
		},
		hatchet.WithWorkflowCron(jobCfg.Schedule),
		hatchet.WithWorkflowDescription(
			"Dispatch anomalous prices processing into per-year Hatchet runs",
		),
		hatchet.WithRetries(jobCfg.RetryAttempts),
		hatchet.WithRetryBackoff(hatchetRetryFactor, max(int(retryDelay.Seconds()), 1)),
		hatchet.WithScheduleTimeout(timeout),
		hatchet.WithExecutionTimeout(timeout),
	)

	return []hatchet.WorkflowBase{yearTask, dispatcher}, nil
}

func buildManualWorkflows(pool *pgxpool.Pool, client *hatchet.Client) []hatchet.WorkflowBase {
	regionBackfillTask := client.NewStandaloneTask(
		"backfill_contract_region_ids",
		func(ctx hatchet.Context, input regionBackfillInput) (*regionBackfillResult, error) {
			taskCtx, cancel := context.WithTimeout(ctx, manualTaskTimeout)
			defer cancel()

			result, err := runBackfillContractRegionIDs(taskCtx, pool, input.BatchSize)
			if err != nil {
				return nil, err
			}

			return &regionBackfillResult{
				Status:     "ok",
				RetryCount: ctx.RetryCount(),
				FinishedAt: time.Now().UTC().Format(time.RFC3339),
				Scanned:    result.Scanned,
				Resolved:   result.Resolved,
				Updated:    result.Updated,
				Unresolved: result.Unresolved,
			}, nil
		},
		hatchet.WithWorkflowDescription("Backfill contracts.region_id for existing contracts"),
		hatchet.WithRetries(manualRegionBackfillRetries),
		hatchet.WithRetryBackoff(hatchetRetryFactor, int(defaultRetryDelay.Seconds())),
		hatchet.WithScheduleTimeout(manualTaskTimeout),
		hatchet.WithExecutionTimeout(manualTaskTimeout),
		hatchet.WithConcurrency(singletonConcurrency("backfill_contract_region_ids")),
	)

	return []hatchet.WorkflowBase{regionBackfillTask}
}

func buildMaintenanceJobSpecs(cfg *config.Config, pool *pgxpool.Pool) []jobSpec {
	return []jobSpec{
		{
			Name:        "process_analytics",
			Description: "Refresh analytics caches",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessAnalytics.Enabled,
				cfg.Cron.Jobs.ProcessAnalytics.Schedule,
				cfg.Cron.Jobs.ProcessAnalytics.RetryAttempts,
				cfg.Cron.Jobs.ProcessAnalytics.RetryDelay,
				cfg.Cron.Jobs.ProcessAnalytics.Singleton,
				cfg.Cron.Jobs.ProcessAnalytics.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return processanalytics.RunProcessAnalyticsCron(runCtx, cfg, pool)
			},
		},
		{
			Name:        "process_suspicious_contracts",
			Description: "Recalculate suspicious contracts scores",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessSuspiciousContracts.Enabled,
				cfg.Cron.Jobs.ProcessSuspiciousContracts.Schedule,
				cfg.Cron.Jobs.ProcessSuspiciousContracts.RetryAttempts,
				cfg.Cron.Jobs.ProcessSuspiciousContracts.RetryDelay,
				cfg.Cron.Jobs.ProcessSuspiciousContracts.Singleton,
				cfg.Cron.Jobs.ProcessSuspiciousContracts.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return processsuspiciouscontracts.RunProcessSuspiciousContractsCron(
					runCtx,
					cfg,
					pool,
				)
			},
		},
	}
}

func buildSyncJobSpec(cfg *config.Config, pool *pgxpool.Pool) jobSpec {
	return jobSpec{
		Name:        "sync_contracts",
		Description: "Sync contracts updated in last day",
		Config: newJobRuntimeConfig(
			cfg.Cron.Jobs.SyncContracts.Enabled,
			cfg.Cron.Jobs.SyncContracts.Schedule,
			cfg.Cron.Jobs.SyncContracts.RetryAttempts,
			cfg.Cron.Jobs.SyncContracts.RetryDelay,
			cfg.Cron.Jobs.SyncContracts.Singleton,
			cfg.Cron.Jobs.SyncContracts.Timeout,
		),
		Run: func(runCtx context.Context) error { return runSyncContractsOnce(runCtx, cfg, pool) },
	}
}

func newJobRuntimeConfig(
	enabled bool,
	schedule string,
	retryAttempts int,
	retryDelay string,
	singleton bool,
	timeout string,
) jobRuntimeConfig {
	return jobRuntimeConfig{
		Enabled:       enabled,
		Schedule:      schedule,
		RetryAttempts: retryAttempts,
		RetryDelay:    retryDelay,
		Singleton:     singleton,
		Timeout:       timeout,
	}
}

func newCronTask(
	pool *pgxpool.Pool,
	client *hatchet.Client,
	telemetry *crontelemetry.JobTelemetryManager,
	spec jobSpec,
) (*hatchet.StandaloneTask, error) {
	timeout, err := time.ParseDuration(spec.Config.Timeout)
	if err != nil {
		return nil, fmt.Errorf("parse timeout: %w", err)
	}

	retryDelay := defaultRetryDelay
	if spec.Config.RetryDelay != "" {
		retryDelay, err = time.ParseDuration(spec.Config.RetryDelay)
		if err != nil {
			return nil, fmt.Errorf("parse retry delay: %w", err)
		}
	}

	options := []hatchet.StandaloneTaskOption{
		hatchet.WithWorkflowCron(spec.Config.Schedule),
		hatchet.WithWorkflowDescription(spec.Description),
		hatchet.WithRetries(spec.Config.RetryAttempts),
		hatchet.WithRetryBackoff(hatchetRetryFactor, max(int(retryDelay.Seconds()), 1)),
		hatchet.WithScheduleTimeout(timeout),
		hatchet.WithExecutionTimeout(timeout),
	}
	if spec.Config.Singleton {
		options = append(options, hatchet.WithConcurrency(singletonConcurrency(spec.Name)))
	}

	return client.NewStandaloneTask(
		spec.Name,
		func(ctx hatchet.Context, _ struct{}) (*jobResult, error) {
			return executeJob(ctx, telemetry, spec, timeout)
		},
		options...,
	), nil
}

func singletonConcurrency(key string) *types.Concurrency {
	maxRuns := int32(1)
	strategy := types.GroupRoundRobin
	return &types.Concurrency{
		Expression:    fmt.Sprintf("%q", key),
		MaxRuns:       &maxRuns,
		LimitStrategy: &strategy,
	}
}

func executeJob(
	ctx hatchet.Context,
	telemetry *crontelemetry.JobTelemetryManager,
	spec jobSpec,
	timeout time.Duration,
) (*jobResult, error) {
	taskCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	startedAt := time.Now()

	record, telemetryErr := telemetry.StartJobExecution(
		taskCtx,
		spec.Name,
		uuid.NewString(),
		map[string]any{
			"worker": "hatchet",
		},
	)
	if telemetryErr != nil {
		logger.Error(
			taskCtx,
			"Failed to start Hatchet job telemetry",
			logger.WithError(telemetryErr),
		)
	}
	logger.Info(
		taskCtx,
		"Hatchet job started",
		slog.String("job", spec.Name),
		slog.Int("retry_count", ctx.RetryCount()),
	)

	runErr := spec.Run(taskCtx)
	status := crontelemetry.JobStatusCompleted
	if runErr != nil {
		status = crontelemetry.JobStatusFailed
	}
	completeTelemetryRecord(taskCtx, telemetry, record, status, startedAt, runErr)

	if runErr != nil {
		logger.Error(
			taskCtx,
			"Hatchet job failed",
			slog.String("job", spec.Name),
			slog.Int("retry_count", ctx.RetryCount()),
			logger.WithError(runErr),
		)
		return nil, runErr
	}

	logger.Info(
		taskCtx,
		"Hatchet job completed",
		slog.String("job", spec.Name),
		slog.Int("retry_count", ctx.RetryCount()),
	)

	return &jobResult{
		Status:     "ok",
		RetryCount: ctx.RetryCount(),
		FinishedAt: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func runSyncContractsOnce(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	contractRepository := contractrepo.NewContractRepository(pool)
	configRepository := serviceconfigrepo.NewRepository(pool)
	service := contractservice.NewContractService(contractRepository, configRepository)

	return appsynccontracts.RunSyncContractsOnce(ctx, cfg, service)
}

func runBackfillContractRegionIDs(
	ctx context.Context,
	pool *pgxpool.Pool,
	batchSize int,
) (contractservice.RegionBackfillResult, error) {
	contractRepository := contractrepo.NewContractRepository(pool)
	configRepository := serviceconfigrepo.NewRepository(pool)
	service := contractservice.NewContractService(contractRepository, configRepository)

	return service.BackfillContractRegionIDs(ctx, batchSize)
}

func completeTelemetryRecord(
	ctx context.Context,
	telemetry *crontelemetry.JobTelemetryManager,
	record *crontelemetry.JobTelemetryRecord,
	status crontelemetry.JobStatus,
	startedAt time.Time,
	runErr error,
) {
	if record == nil {
		return
	}

	cleanupCtx, cancel := detachedContext(ctx)
	defer cancel()
	duration := time.Since(startedAt)
	if err := telemetry.CompleteJobExecution(
		cleanupCtx,
		record.ID,
		status,
		&duration,
		runErr,
	); err != nil {
		logger.Error(cleanupCtx, "Failed to complete Hatchet job telemetry", logger.WithError(err))
	}
}

func detachedContext(ctx context.Context) (context.Context, context.CancelFunc) {
	cleanupCtx := logger.WithLogger(context.Background(), logger.FromContext(ctx))

	return context.WithTimeout(cleanupCtx, cleanupTimeout)
}
