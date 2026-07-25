package syncworker

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	bootstrappostgres "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/postgres"
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	syncpipelinerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/e2elifecycle"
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

type unloadRequestsProcessor interface {
	ProcessUnloadRequestsOnce(context.Context) (int, error)
}

func Main() {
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
	e2eLifecyclePool, err := e2elifecycle.OpenConfiguredPool(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, "E2E lifecycle database setup error", logger.WithError(err))
	}
	if e2eLifecyclePool != nil {
		defer e2eLifecyclePool.Close()
	}

	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err = run(runCtx, cfg, pool, e2eLifecyclePool); err != nil {
		logger.Fatal(ctx, "Sync worker stopped with error", logger.WithError(err))
	}
}

func run(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
	e2eLifecyclePool *pgxpool.Pool,
) error {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	workerID := fmt.Sprintf("%s-%d", hostname, os.Getpid())

	queries := db.New(pool)
	queriesForTx := func(tx pgx.Tx) Queries {
		return db.New(tx)
	}
	configRepository := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	svc := newSyncPipelineService(pool, configRepository, queries, queriesForTx)
	unloadSvc, err := unloadexcelbootstrap.BuildService(ctx, cfg, unloadexcelbootstrap.Dependencies{
		TxSource: pool,
		Queries:  queries,
		QueriesForTx: func(tx pgx.Tx) unloadexcelbootstrap.Queries {
			return queriesForTx(tx)
		},
		WorkerID:         workerID,
		E2ELifecyclePool: e2eLifecyclePool,
		E2EQueriesForConn: func(conn *pgxpool.Conn) e2elifecycle.Queries {
			return db.New(conn)
		},
	})
	if err != nil {
		return fmt.Errorf("create unload excel service: %w", err)
	}
	go runUnloadRequestsLoop(ctx, unloadLoopInterval, unloadSvc)

	logger.Info(ctx, "Starting contract sync worker", slog.String("worker_id", workerID))

	go runSyncPipelineLoop(
		ctx,
		workerLoopInterval,
		"contract_chunks",
		func(ctx context.Context) (int, error) {
			return svc.ProcessContractChunksOnce(ctx, *cfg, workerID)
		},
	)
	go runSyncPipelineLoop(
		ctx,
		workerLoopInterval,
		"archival_tasks",
		func(ctx context.Context) (int, error) {
			return svc.ProcessArchivalContractSyncTasksOnce(ctx, *cfg, workerID)
		},
	)
	go runSyncPipelineLoop(
		ctx,
		workerLoopInterval,
		"tender_jobs",
		func(ctx context.Context) (int, error) {
			return svc.ProcessTenderParticipantsOnce(ctx, *cfg, workerID)
		},
	)

	<-ctx.Done()
	return nil
}

func runSyncPipelineLoop(
	ctx context.Context,
	interval time.Duration,
	name string,
	process func(context.Context) (int, error),
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processedCount, processErr := process(ctx)
			if processErr != nil {
				logger.Error(ctx, name+" worker loop failed", logger.WithError(processErr))
				continue
			}

			if processedCount > 0 {
				logger.Info(ctx, "Sync pipeline loop completed",
					slog.String("loop", name),
					slog.Int("processed", processedCount),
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
	txSource interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	configRepository *serviceconfigsvc.Service,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
) *syncpipelineservice.Service {
	contractService := contractservice.NewContractService(
		contractrepo.NewRepository(
			queries,
			txSource,
			func(tx pgx.Tx) contractrepo.Queries { return queriesForTx(tx) },
		),
		configRepository,
	)
	return syncpipelineservice.NewService(
		configRepository,
		contractService,
		syncpipelinerepo.NewRepository(
			txSource,
			queries,
			func(tx pgx.Tx) syncpipelinerepo.Queries { return queriesForTx(tx) },
		),
		contractService,
	)
}

func setupDatabase(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	return bootstrappostgres.Open(ctx, cfg, bootstrappostgres.Profile{
		MaxConns:          4,
		MaxConnLifetime:   maxConnectionLifetime,
		MaxConnIdleTime:   maxConnectionIdleTime,
		ConnectTimeout:    databaseConnectTimeout,
		HealthCheckPeriod: time.Minute,
		StatementTimeout:  statementTimeout,
		LockTimeout:       lockTimeout,
		Ping:              true,
	})
}
