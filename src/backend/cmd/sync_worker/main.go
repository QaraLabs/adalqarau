package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	acceleratedpayments "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	analyticsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/analytics"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	contractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	contractsumincrease "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	customersuppliersvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/customer_supplier"
	jointbidders "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	minimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	partnershipintensity "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	superdumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
	unloadexcelwiring "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel/wiring"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/dbpool"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxConnectionLifetime  = 30 * time.Minute
	maxConnectionIdleTime  = 5 * time.Minute
	databaseConnectTimeout = 10 * time.Second
	statementTimeout       = "170min"
	lockTimeout            = "10min"
	workerLoopInterval     = 5 * time.Second
	unloadLoopInterval     = 5 * time.Second
)

type indicatorProcessorFunc func(context.Context) error

func (f indicatorProcessorFunc) Process(ctx context.Context) error {
	return f(ctx)
}

type unloadRequestsProcessor interface {
	ProcessUnloadRequestsOnce(context.Context) (int, error)
}

func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: load config: %v\n", err)
		os.Exit(1)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := setupDatabase(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, "Database setup error", logger.WithError(err))
	}
	defer pool.Close()

	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err = run(runCtx, cfg, pool); err != nil {
		logger.Fatal(ctx, "Sync worker stopped with error", logger.WithError(err))
	}
}

func run(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	workerID := fmt.Sprintf("%s-%d", hostname, os.Getpid())

	queries := db.New(pool)
	configRepository := serviceconfigsvc.NewService(pool)
	analyticsProcessor := newAnalyticsRealtimeProcessor(
		analyticsservice.NewService(queries),
		configRepository,
	)
	analyticsProcessor.Start(ctx)
	defer func() {
		if waitErr := analyticsProcessor.Wait(context.WithoutCancel(ctx)); waitErr != nil {
			logger.Error(ctx, "Wait for analytics processor failed", logger.WithError(waitErr))
		}
	}()

	svc := newSyncPipelineService(pool, configRepository, queries)
	unloadSvc, err := unloadexcelwiring.BuildService(ctx, cfg, pool)
	if err != nil {
		return fmt.Errorf("create unload excel service: %w", err)
	}
	ticker := time.NewTicker(workerLoopInterval)
	defer ticker.Stop()
	go runUnloadRequestsLoop(ctx, unloadLoopInterval, unloadSvc)

	logger.Info(ctx, "Starting contract sync worker", slog.String("worker_id", workerID))

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			contractCount, contractErr := svc.ProcessContractChunksOnce(ctx, *cfg, workerID)
			if contractErr != nil {
				logger.Error(ctx, "Contract sync worker loop failed", logger.WithError(contractErr))
			}

			archivalCount, archivalErr := svc.ProcessArchivalContractSyncTasksOnce(
				ctx,
				*cfg,
				workerID,
			)
			if archivalErr != nil {
				logger.Error(
					ctx,
					"Archival contract sync worker loop failed",
					logger.WithError(archivalErr),
				)
			}

			tenderCount, tenderErr := svc.ProcessTenderParticipantsOnce(ctx, *cfg, workerID)
			if tenderErr != nil {
				logger.Error(
					ctx,
					"Tender participant sync worker loop failed",
					logger.WithError(tenderErr),
				)
			}

			indicatorCount, indicatorErr := svc.ProcessIndicatorRecomputeTasksOnce(ctx, workerID)
			if indicatorErr != nil {
				logger.Error(
					ctx,
					"Indicator recompute worker loop failed",
					logger.WithError(indicatorErr),
				)
			}

			if contractCount > 0 || archivalCount > 0 || tenderCount > 0 || indicatorCount > 0 {
				analyticsProcessor.Trigger()
			}

			if contractCount > 0 ||
				archivalCount > 0 ||
				tenderCount > 0 ||
				indicatorCount > 0 {
				logger.Info(ctx, "Contract sync worker loop completed",
					slog.Int("contract_chunks", contractCount),
					slog.Int("archival_tasks", archivalCount),
					slog.Int("tender_jobs", tenderCount),
					slog.Int("indicator_tasks", indicatorCount),
				)
			}
		}
	}
}

func runUnloadRequestsLoop(
	ctx context.Context,
	interval time.Duration,
	unloadProcessor unloadRequestsProcessor,
) {
	if unloadProcessor == nil {
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			unloadCount, unloadErr := unloadProcessor.ProcessUnloadRequestsOnce(ctx)
			if unloadErr != nil {
				logger.Error(
					ctx,
					"Unload requests processing loop failed",
					logger.WithError(unloadErr),
				)
				continue
			}

			if unloadCount > 0 {
				logger.Info(
					ctx,
					"Unload requests processing loop completed",
					slog.Int("unload_requests", unloadCount),
				)
			}
		}
	}
}

func newSyncPipelineService(
	pool *pgxpool.Pool,
	configRepository *serviceconfigsvc.Service,
	queries *db.Queries,
) *syncpipelineservice.Service {
	if configRepository == nil {
		configRepository = serviceconfigsvc.NewService(pool)
	}

	if queries == nil {
		queries = db.New(pool)
	}

	contractService := contractservice.NewContractService(pool, configRepository)
	customerSupplierService := customersuppliersvc.NewService(pool)
	indicatorProcessors := newIndicatorProcessors(
		pool,
		queries,
		configRepository,
		customerSupplierService,
	)

	return syncpipelineservice.NewService(
		configRepository,
		contractService,
		pool,
		queries,
		contractService,
		indicatorProcessors,
	)
}

func newIndicatorProcessors(
	pool *pgxpool.Pool,
	queries *db.Queries,
	configRepository *serviceconfigsvc.Service,
	customerSupplierService *customersuppliersvc.Service,
) []syncpipelineservice.IndicatorProcessor {
	contractDiffService := contractsumincrease.NewContractDiffService(
		queries,
		customerSupplierService,
		configRepository,
		nil,
		nil,
	)
	problematicService := acceleratedpayments.NewProblematicContractService(
		queries,
		customerSupplierService,
		configRepository,
		nil,
		nil,
	)
	dumpingService := superdumping.NewDumpingContractsService(
		queries,
		customerSupplierService,
		configRepository,
		nil,
		nil,
	)
	minimalDumpingService := minimaldumping.NewMinimalDumpingContractsService(
		queries,
		customerSupplierService,
		configRepository,
		nil,
		nil,
	)
	anomalousPricesService := anomalousprices.NewService(
		pool,
		configRepository,
		customerSupplierService,
		nil,
		nil,
	)
	contractFragmentationService := contractfragmentation.NewContractFragmentationService(
		pool,
		customerSupplierService,
		configRepository,
		nil,
		nil,
	)
	partnershipService := partnershipintensity.NewCustomerSupplierPairService(
		queries,
		customerSupplierService,
		configRepository,
		nil,
		nil,
	)
	jointBiddersService := jointbidders.NewService(
		queries,
		customerSupplierService,
		configRepository,
		nil,
		nil,
	)

	return []syncpipelineservice.IndicatorProcessor{
		indicatorProcessorFunc(contractDiffService.ProcessContractDiffs),
		indicatorProcessorFunc(problematicService.ProcessProblematicContracts),
		indicatorProcessorFunc(dumpingService.ProcessDumpingContracts),
		indicatorProcessorFunc(minimalDumpingService.ProcessMinimalDumpingContracts),
		indicatorProcessorFunc(anomalousPricesService.ProcessAnomalousPrices),
		indicatorProcessorFunc(contractFragmentationService.ProcessContractFragmentations),
		indicatorProcessorFunc(partnershipService.ProcessContractsForPairs),
		indicatorProcessorFunc(jointBiddersService.ProcessFrequentCobidders),
		indicatorProcessorFunc(jointBiddersService.ProcessFrequentCobidders3),
	}
}

func setupDatabase(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	hostPort := net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	parseConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	parseConfig.MaxConnLifetime = maxConnectionLifetime
	parseConfig.MaxConnIdleTime = maxConnectionIdleTime
	parseConfig.ConnConfig.ConnectTimeout = databaseConnectTimeout
	parseConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	parseConfig.ConnConfig.RuntimeParams["statement_timeout"] = statementTimeout
	parseConfig.ConnConfig.RuntimeParams["lock_timeout"] = lockTimeout
	if err = dbpool.ApplyEnv(parseConfig, dbpool.Options{
		MaxConns:          4,
		HealthCheckPeriod: time.Minute,
	}); err != nil {
		return nil, fmt.Errorf("configure database pool: %w", err)
	}

	pgxPool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	if err = pgxPool.Ping(ctx); err != nil {
		pgxPool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pgxPool, nil
}
