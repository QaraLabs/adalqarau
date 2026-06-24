package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/collect_enstru_prices"
	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_accelerated_payments"
	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_analytics"
	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_contract_fragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_contract_sum_increase"
	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_joint_bidders"
	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_minimal_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_partnership_intensity"
	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_super_dumping"
	"github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/process_suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/config"
	appsynccontracts "github.com/QaraLabs/adalqarau/src/backend/internal/app/sync_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	syncpipelinerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	processanomalouspricesservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	customersuppliersvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/customer_supplier"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/hatchet-dev/hatchet/pkg/client/types"
	hatchet "github.com/hatchet-dev/hatchet/sdks/go"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	hatchetRetryFactor          = 2
	defaultRetryDelay           = 30 * time.Second
	manualTaskTimeout           = 2 * time.Hour
	manualArchivalTaskTimeout   = 24 * time.Hour
	manualResyncScheduleTimeout = 72 * time.Hour
	manualRegionBackfillRetries = 1
	manualContractResyncRetries = 1
	contractResyncDefaultFrom   = "2016-01-01"
	contractResyncDefaultDays   = 31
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

type contractResyncInput struct {
	From      string `json:"from"`
	To        string `json:"to"`
	ChunkDays int    `json:"chunk_days"`
}

type contractResyncResult struct {
	Status           string `json:"status"`
	RetryCount       int    `json:"retry_count"`
	FinishedAt       string `json:"finished_at"`
	From             string `json:"from"`
	To               string `json:"to"`
	ChunksDispatched int    `json:"chunks_dispatched"`
}

type contractFinYearInput struct {
	Year int `json:"year"`
}

type contractFinYearResult struct {
	Status     string `json:"status"`
	RetryCount int    `json:"retry_count"`
	FinishedAt string `json:"finished_at"`
	Year       int    `json:"year"`
}

type contractFinYearRangeInput struct {
	FromYear int `json:"from_year"`
	ToYear   int `json:"to_year"`
}

type contractFinYearRangeResult struct {
	Status          string `json:"status"`
	RetryCount      int    `json:"retry_count"`
	FinishedAt      string `json:"finished_at"`
	FromYear        int    `json:"from_year"`
	ToYear          int    `json:"to_year"`
	YearsDispatched int    `json:"years_dispatched"`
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
	specs := buildJobSpecs(cfg, pool)
	anomalousWorkflows, err := buildAnomalousPricesWorkflows(cfg, pool, client)
	if err != nil {
		return nil, err
	}
	manualWorkflows := buildManualWorkflows(cfg, pool, client)
	legacyWorkflows := buildLegacyWorkflows(client)
	workflows := make(
		[]hatchet.WorkflowBase,
		0,
		len(specs)+len(anomalousWorkflows)+len(manualWorkflows)+len(legacyWorkflows),
	)
	workflows = append(workflows, anomalousWorkflows...)
	workflows = append(workflows, manualWorkflows...)
	workflows = append(workflows, legacyWorkflows...)
	for _, spec := range specs {
		if !spec.Config.Enabled {
			logger.Info(ctx, "Hatchet workflow disabled", slog.String("workflow", spec.Name))
			continue
		}

		workflow, workflowErr := newCronTask(client, spec)
		if workflowErr != nil {
			return nil, fmt.Errorf("create workflow %s: %w", spec.Name, workflowErr)
		}

		workflows = append(workflows, workflow)
	}

	return workflows, nil
}

func buildLegacyWorkflows(client *hatchet.Client) []hatchet.WorkflowBase {
	return []hatchet.WorkflowBase{
		client.NewStandaloneTask(
			"process_frequent_cobidders",
			func(ctx hatchet.Context, _ struct{}) (*jobResult, error) {
				return &jobResult{
					Status:     "retired",
					RetryCount: ctx.RetryCount(),
					FinishedAt: time.Now().UTC().Format(time.RFC3339),
				}, nil
			},
			hatchet.WithWorkflowDescription(
				"Retired combined frequent cobidders workflow; pairs and triples run separately",
			),
			hatchet.WithRetries(0),
			hatchet.WithScheduleTimeout(time.Minute),
			hatchet.WithExecutionTimeout(time.Minute),
			hatchet.WithConcurrency(singletonConcurrency("process_frequent_cobidders")),
		),
	}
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
			Run: func(runCtx context.Context) error {
				return process_contract_sum_increase.RunContractDiffCron(runCtx, cfg, pool)
			},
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
				return process_contract_fragmentation.RunContractFragmentationCron(
					runCtx,
					cfg,
					pool,
				)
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
			Run: func(runCtx context.Context) error {
				return process_partnership_intensity.RunProcessPairsCron(runCtx, cfg, pool)
			},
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
				return process_accelerated_payments.RunProblematicContractsCron(runCtx, cfg, pool)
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
				return process_super_dumping.RunProcessDumpingContractsCron(runCtx, cfg, pool)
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
				return process_minimal_dumping.RunProcessMinimalDumpingContractsCron(
					runCtx,
					cfg,
					pool,
				)
			},
		},
		{
			Name:        "process_frequent_cobidders_pairs",
			Description: "Process frequent cobidders pair indicators",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.Enabled,
				cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.Schedule,
				cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.RetryAttempts,
				cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.RetryDelay,
				cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.Singleton,
				cfg.Cron.Jobs.ProcessFrequentCobiddersPairs.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return process_joint_bidders.RunProcessFrequentCobiddersPairsCron(
					runCtx,
					cfg,
					pool,
				)
			},
		},
		{
			Name:        "process_frequent_cobidders_triples",
			Description: "Process frequent cobidders triple indicators",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.ProcessFrequentCobiddersTriples.Enabled,
				cfg.Cron.Jobs.ProcessFrequentCobiddersTriples.Schedule,
				cfg.Cron.Jobs.ProcessFrequentCobiddersTriples.RetryAttempts,
				cfg.Cron.Jobs.ProcessFrequentCobiddersTriples.RetryDelay,
				cfg.Cron.Jobs.ProcessFrequentCobiddersTriples.Singleton,
				cfg.Cron.Jobs.ProcessFrequentCobiddersTriples.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return process_joint_bidders.RunProcessFrequentCobiddersTriplesCron(
					runCtx,
					cfg,
					pool,
				)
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
				return collect_enstru_prices.RunCollectEnstruPricesCron(runCtx, cfg, pool)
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

			configRepo := serviceconfigsvc.NewService(pool)
			customerSupplierRepo := customersuppliersvc.NewService(pool)
			svc := processanomalouspricesservice.NewService(
				pool,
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

			configRepo := serviceconfigsvc.NewService(pool)
			svc := processanomalouspricesservice.NewService(
				pool,
				configRepo,
				nil,
				nil,
				nil,
			)
			years, yearsErr := svc.ListAnomalousPricesYears(taskCtx)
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

func buildManualWorkflows(
	cfg *config.Config,
	pool *pgxpool.Pool,
	client *hatchet.Client,
) []hatchet.WorkflowBase {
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

	contractRangeTask := client.NewStandaloneTask(
		"resync_contracts_range",
		runContractResyncRange(cfg, pool),
		hatchet.WithWorkflowDescription("Resync contracts for one date range"),
		hatchet.WithRetries(manualContractResyncRetries),
		hatchet.WithRetryBackoff(hatchetRetryFactor, int(defaultRetryDelay.Seconds())),
		hatchet.WithScheduleTimeout(manualResyncScheduleTimeout),
		hatchet.WithExecutionTimeout(manualTaskTimeout),
	)

	contractFullTask := client.NewStandaloneTask(
		"resync_contracts_all",
		runContractResyncAll(pool, contractRangeTask),
		hatchet.WithWorkflowDescription("Dispatch full contract resync into date range runs"),
		hatchet.WithRetries(manualContractResyncRetries),
		hatchet.WithRetryBackoff(hatchetRetryFactor, int(defaultRetryDelay.Seconds())),
		hatchet.WithScheduleTimeout(manualResyncScheduleTimeout),
		hatchet.WithExecutionTimeout(manualTaskTimeout),
		hatchet.WithConcurrency(singletonConcurrency("resync_contracts_all")),
	)

	contractFinYearTask := client.NewStandaloneTask(
		"resync_contracts_fin_year",
		runContractResyncFinYear(cfg, pool),
		hatchet.WithWorkflowDescription("Resync contracts for one financial year"),
		hatchet.WithRetries(manualContractResyncRetries),
		hatchet.WithRetryBackoff(hatchetRetryFactor, int(defaultRetryDelay.Seconds())),
		hatchet.WithScheduleTimeout(manualResyncScheduleTimeout),
		hatchet.WithExecutionTimeout(manualTaskTimeout),
	)

	archivalContractFinYearTask := client.NewStandaloneTask(
		"resync_archival_contracts_fin_year",
		runArchivalContractResyncFinYear(cfg, pool),
		hatchet.WithWorkflowDescription("Resync archival ObContract rows for one financial year"),
		hatchet.WithRetries(manualContractResyncRetries),
		hatchet.WithRetryBackoff(hatchetRetryFactor, int(defaultRetryDelay.Seconds())),
		hatchet.WithScheduleTimeout(manualResyncScheduleTimeout),
		hatchet.WithExecutionTimeout(manualArchivalTaskTimeout),
		hatchet.WithConcurrency(singletonConcurrency("resync_archival_contracts_fin_year")),
	)

	archivalContractAllTask := client.NewStandaloneTask(
		"resync_archival_contracts_all",
		runArchivalContractResyncAll(archivalContractFinYearTask),
		hatchet.WithWorkflowDescription("Dispatch archival ObContract resync into per-year runs"),
		hatchet.WithRetries(manualContractResyncRetries),
		hatchet.WithRetryBackoff(hatchetRetryFactor, int(defaultRetryDelay.Seconds())),
		hatchet.WithScheduleTimeout(manualResyncScheduleTimeout),
		hatchet.WithExecutionTimeout(manualArchivalTaskTimeout),
		hatchet.WithConcurrency(singletonConcurrency("resync_archival_contracts_all")),
	)

	return []hatchet.WorkflowBase{
		regionBackfillTask,
		contractRangeTask,
		contractFullTask,
		contractFinYearTask,
		archivalContractFinYearTask,
		archivalContractAllTask,
	}
}

func runContractResyncRange(
	cfg *config.Config,
	pool *pgxpool.Pool,
) func(hatchet.Context, contractResyncInput) (*contractResyncResult, error) {
	return func(ctx hatchet.Context, input contractResyncInput) (*contractResyncResult, error) {
		syncFrom, syncTo, err := parseContractResyncRange(input)
		if err != nil {
			return nil, err
		}

		taskCtx, cancel := context.WithTimeout(ctx, manualArchivalTaskTimeout)
		defer cancel()

		if err = runSyncContractsDateRange(taskCtx, cfg, pool, syncFrom, syncTo); err != nil {
			return nil, err
		}

		return &contractResyncResult{
			Status:     "ok",
			RetryCount: ctx.RetryCount(),
			FinishedAt: time.Now().UTC().Format(time.RFC3339),
			From:       syncFrom.Format(time.DateOnly),
			To:         syncTo.Format(time.DateOnly),
		}, nil
	}
}

func runContractResyncFinYear(
	cfg *config.Config,
	pool *pgxpool.Pool,
) func(hatchet.Context, contractFinYearInput) (*contractFinYearResult, error) {
	return func(ctx hatchet.Context, input contractFinYearInput) (*contractFinYearResult, error) {
		if input.Year < contractmodel.MinFinYear {
			return nil, fmt.Errorf("year must be >= %d", contractmodel.MinFinYear)
		}
		if input.Year > time.Now().UTC().Year()+1 {
			return nil, fmt.Errorf("year must not be in the far future: %d", input.Year)
		}

		taskCtx, cancel := context.WithTimeout(ctx, manualTaskTimeout)
		defer cancel()

		if err := runSyncContractsFinYear(taskCtx, cfg, pool, input.Year); err != nil {
			return nil, err
		}

		return &contractFinYearResult{
			Status:     "ok",
			RetryCount: ctx.RetryCount(),
			FinishedAt: time.Now().UTC().Format(time.RFC3339),
			Year:       input.Year,
		}, nil
	}
}

func runArchivalContractResyncFinYear(
	cfg *config.Config,
	pool *pgxpool.Pool,
) func(hatchet.Context, contractFinYearInput) (*contractFinYearResult, error) {
	return func(ctx hatchet.Context, input contractFinYearInput) (*contractFinYearResult, error) {
		if err := validateContractFinYear(input.Year); err != nil {
			return nil, err
		}

		taskCtx, cancel := context.WithTimeout(ctx, manualTaskTimeout)
		defer cancel()

		if err := runSyncArchivalContractsFinYear(taskCtx, cfg, pool, input.Year); err != nil {
			return nil, err
		}

		return &contractFinYearResult{
			Status:     "ok",
			RetryCount: ctx.RetryCount(),
			FinishedAt: time.Now().UTC().Format(time.RFC3339),
			Year:       input.Year,
		}, nil
	}
}

func runArchivalContractResyncAll(
	archivalContractFinYearTask *hatchet.StandaloneTask,
) func(hatchet.Context, contractFinYearRangeInput) (*contractFinYearRangeResult, error) {
	return func(ctx hatchet.Context, input contractFinYearRangeInput) (*contractFinYearRangeResult, error) {
		fromYear := input.FromYear
		if fromYear == 0 {
			fromYear = contractmodel.MinFinYear
		}

		toYear := input.ToYear
		if toYear == 0 {
			toYear = time.Now().UTC().Year()
		}

		if err := validateContractFinYear(fromYear); err != nil {
			return nil, fmt.Errorf("from_year: %w", err)
		}
		if err := validateContractFinYear(toYear); err != nil {
			return nil, fmt.Errorf("to_year: %w", err)
		}
		if fromYear > toYear {
			return nil, fmt.Errorf("from_year must be <= to_year")
		}

		taskCtx, cancel := context.WithTimeout(ctx, manualTaskTimeout)
		defer cancel()

		dispatched := 0
		for year := fromYear; year <= toYear; year++ {
			if _, err := archivalContractFinYearTask.RunNoWait(
				taskCtx,
				contractFinYearInput{Year: year},
			); err != nil {
				return nil, fmt.Errorf("dispatch archival year %d: %w", year, err)
			}
			dispatched++
		}

		return &contractFinYearRangeResult{
			Status:          "dispatched",
			RetryCount:      ctx.RetryCount(),
			FinishedAt:      time.Now().UTC().Format(time.RFC3339),
			FromYear:        fromYear,
			ToYear:          toYear,
			YearsDispatched: dispatched,
		}, nil
	}
}

func validateContractFinYear(year int) error {
	if year < contractmodel.MinFinYear {
		return fmt.Errorf("year must be >= %d", contractmodel.MinFinYear)
	}
	if year > time.Now().UTC().Year()+1 {
		return fmt.Errorf("year must not be in the far future: %d", year)
	}

	return nil
}

func runContractResyncAll(
	pool *pgxpool.Pool,
	contractRangeTask *hatchet.StandaloneTask,
) func(hatchet.Context, contractResyncInput) (*contractResyncResult, error) {
	return func(ctx hatchet.Context, input contractResyncInput) (*contractResyncResult, error) {
		syncFrom, syncTo, err := parseContractResyncRange(input)
		if err != nil {
			return nil, err
		}

		chunkDays := input.ChunkDays
		if chunkDays <= 0 {
			chunkDays = contractResyncDefaultDays
		}

		taskCtx, cancel := context.WithTimeout(ctx, manualTaskTimeout)
		defer cancel()

		syncSvc, enabled, pipelineErr := newSyncPipelineService(taskCtx, pool)
		if pipelineErr != nil {
			return nil, pipelineErr
		}
		if enabled {
			dispatched, enqueueErr := syncSvc.EnqueueRange(taskCtx, syncFrom, syncTo, chunkDays)
			if enqueueErr != nil {
				return nil, enqueueErr
			}

			return &contractResyncResult{
				Status:           "enqueued",
				RetryCount:       ctx.RetryCount(),
				FinishedAt:       time.Now().UTC().Format(time.RFC3339),
				From:             syncFrom.Format(time.DateOnly),
				To:               syncTo.Format(time.DateOnly),
				ChunksDispatched: dispatched,
			}, nil
		}

		dispatched, err := dispatchContractResyncRanges(
			taskCtx,
			contractRangeTask,
			syncFrom,
			syncTo,
			chunkDays,
		)
		if err != nil {
			return nil, err
		}

		return &contractResyncResult{
			Status:           "dispatched",
			RetryCount:       ctx.RetryCount(),
			FinishedAt:       time.Now().UTC().Format(time.RFC3339),
			From:             syncFrom.Format(time.DateOnly),
			To:               syncTo.Format(time.DateOnly),
			ChunksDispatched: dispatched,
		}, nil
	}
}

func dispatchContractResyncRanges(
	ctx context.Context,
	contractRangeTask *hatchet.StandaloneTask,
	syncFrom time.Time,
	syncTo time.Time,
	chunkDays int,
) (int, error) {
	dispatched := 0
	for chunkFrom := syncFrom; !chunkFrom.After(syncTo); {
		chunkTo := chunkFrom.AddDate(0, 0, chunkDays-1)
		if chunkTo.After(syncTo) {
			chunkTo = syncTo
		}

		if _, err := contractRangeTask.RunNoWait(
			ctx,
			contractResyncInput{
				From: chunkFrom.Format(time.DateOnly),
				To:   chunkTo.Format(time.DateOnly),
			},
		); err != nil {
			return 0, err
		}

		dispatched++
		chunkFrom = chunkTo.AddDate(0, 0, 1)
	}

	return dispatched, nil
}

func buildMaintenanceJobSpecs(cfg *config.Config, pool *pgxpool.Pool) []jobSpec {
	return []jobSpec{
		{
			Name:        "cleanup_expired_cache",
			Description: "Delete expired API cache rows",
			Config: newJobRuntimeConfig(
				cfg.Cron.Jobs.CleanupExpiredCache.Enabled,
				cfg.Cron.Jobs.CleanupExpiredCache.Schedule,
				cfg.Cron.Jobs.CleanupExpiredCache.RetryAttempts,
				cfg.Cron.Jobs.CleanupExpiredCache.RetryDelay,
				cfg.Cron.Jobs.CleanupExpiredCache.Singleton,
				cfg.Cron.Jobs.CleanupExpiredCache.Timeout,
			),
			Run: func(runCtx context.Context) error {
				return cleanupExpiredCache(runCtx, pool)
			},
		},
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
				return process_analytics.RunProcessAnalyticsCron(runCtx, cfg, pool)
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
				return process_suspicious_contracts.RunProcessSuspiciousContractsCron(
					runCtx,
					cfg,
					pool,
				)
			},
		},
	}
}

func cleanupExpiredCache(ctx context.Context, pool *pgxpool.Pool) error {
	const op = "cleanupExpiredCache"

	if err := db.New(pool).CleanupExpiredCache(ctx); err != nil {
		return fmt.Errorf("%s: delete expired cache rows: %w", op, err)
	}
	return nil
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
	client *hatchet.Client,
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
			return executeJob(ctx, spec, timeout)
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
	spec jobSpec,
	timeout time.Duration,
) (*jobResult, error) {
	taskCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	logger.Info(
		taskCtx,
		"Hatchet job started",
		slog.String("job", spec.Name),
		slog.Int("retry_count", ctx.RetryCount()),
	)

	runErr := spec.Run(taskCtx)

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
	configRepository := serviceconfigsvc.NewService(pool)
	service := contractservice.NewContractService(contractRepository, configRepository)

	syncSvc, enabled, pipelineErr := newSyncPipelineService(ctx, pool)
	if pipelineErr != nil {
		return pipelineErr
	}
	if enabled {
		chunks, enqueueErr := syncSvc.EnqueueIncremental(ctx)
		if enqueueErr != nil {
			return enqueueErr
		}
		logger.Info(ctx, "Incremental contract sync enqueued", slog.Int("chunks", chunks))
		return nil
	}

	return appsynccontracts.RunSyncContractsOnce(ctx, cfg, service)
}

func runSyncContractsDateRange(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
	syncFrom time.Time,
	syncTo time.Time,
) error {
	contractRepository := contractrepo.NewContractRepository(pool)
	configRepository := serviceconfigsvc.NewService(pool)
	service := contractservice.NewContractService(contractRepository, configRepository)

	syncSvc, enabled, pipelineErr := newSyncPipelineService(ctx, pool)
	if pipelineErr != nil {
		return pipelineErr
	}
	if enabled {
		chunks, enqueueErr := syncSvc.EnqueueRange(ctx, syncFrom, syncTo, 0)
		if enqueueErr != nil {
			return enqueueErr
		}
		logger.Info(ctx, "Date range contract sync enqueued",
			slog.Int("chunks", chunks),
			slog.String("from", syncFrom.Format(time.DateOnly)),
			slog.String("to", syncTo.Format(time.DateOnly)))
		return nil
	}

	return service.FetchContractsForDateRange(ctx, *cfg, syncFrom, syncTo)
}

func runSyncContractsFinYear(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
	finYear int,
) error {
	contractRepository := contractrepo.NewContractRepository(pool)
	configRepository := serviceconfigsvc.NewService(pool)
	service := contractservice.NewContractService(contractRepository, configRepository)

	return service.FetchContractsForFinYear(ctx, *cfg, finYear)
}

func runSyncArchivalContractsFinYear(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
	finYear int,
) error {
	contractRepository := contractrepo.NewContractRepository(pool)
	configRepository := serviceconfigsvc.NewService(pool)
	service := contractservice.NewContractService(contractRepository, configRepository)

	return service.FetchArchivalContractsForFinYear(ctx, *cfg, finYear)
}

func newSyncPipelineService(
	ctx context.Context,
	pool *pgxpool.Pool,
) (*syncpipelineservice.Service, bool, error) {
	contractRepository := contractrepo.NewContractRepository(pool)
	configRepository := serviceconfigsvc.NewService(pool)
	syncRepository := syncpipelinerepo.NewRepository(pool)
	contractService := contractservice.NewContractService(contractRepository, configRepository)
	svc := syncpipelineservice.NewService(
		configRepository,
		contractRepository,
		syncRepository,
		contractService,
	)

	cfg, err := svc.BusinessConfig(ctx)
	if err != nil {
		return nil, false, err
	}
	return svc, cfg.ContractSyncPipelineEnabled, nil
}

func parseContractResyncRange(input contractResyncInput) (time.Time, time.Time, error) {
	from := input.From
	if from == "" {
		from = contractResyncDefaultFrom
	}

	to := input.To
	if to == "" {
		to = time.Now().UTC().Format(time.DateOnly)
	}

	syncFrom, err := time.Parse(time.DateOnly, from)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse from: %w", err)
	}

	syncTo, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse to: %w", err)
	}

	if syncTo.Before(syncFrom) {
		return time.Time{}, time.Time{}, errors.New("to must be on or after from")
	}

	return syncFrom, syncTo, nil
}

func runBackfillContractRegionIDs(
	ctx context.Context,
	pool *pgxpool.Pool,
	batchSize int,
) (contractservice.RegionBackfillResult, error) {
	contractRepository := contractrepo.NewContractRepository(pool)
	configRepository := serviceconfigsvc.NewService(pool)
	service := contractservice.NewContractService(contractRepository, configRepository)

	return service.BackfillContractRegionIDs(ctx, batchSize)
}
