package syncworker

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	goszakupadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	bootstrappostgres "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/postgres"
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	syncpipelinerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/syncpipeline"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	syncpipelineservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/syncpipeline"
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
	workerProcessName      = "sync_worker"
	processHeartbeatPeriod = 30 * time.Second
	goszakupRequestTimeout = 30 * time.Second
)

type unloadRequestsProcessor interface {
	ProcessUnloadRequestsOnce(context.Context) (int, error)
}

// Run composes and serves the synchronization worker until the context is canceled.
func Run(ctx context.Context) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := setupDatabase(ctx, cfg)
	if err != nil {
		return fmt.Errorf("setup database: %w", err)
	}
	defer pool.Close()

	if err = run(ctx, cfg, pool); err != nil {
		return fmt.Errorf("run sync worker: %w", err)
	}
	return nil
}

func run(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	workerID := fmt.Sprintf("%s-%d", hostname, os.Getpid())
	queries := db.New(pool)
	runs := scheduledrunrepo.New(queries)
	queriesForTx := func(tx pgx.Tx) Queries {
		return db.New(tx)
	}
	configRepository := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	procurementClient := goszakupadapter.NewProcurementClient(
		cfg.Api.BaseUrl,
		cfg.Api.Token,
		&http.Client{Timeout: goszakupRequestTimeout},
	)
	svc := newSyncPipelineService(
		pool,
		configRepository,
		queries,
		queriesForTx,
		procurementClient,
	)
	unloadSvc, err := unloadexcelbootstrap.BuildWorker(ctx, cfg, unloadexcelbootstrap.Dependencies{
		TxSource: pool,
		Queries:  queries,
		QueriesForTx: func(tx pgx.Tx) unloadexcelbootstrap.Queries {
			return queriesForTx(tx)
		},
		WorkerID: workerID,
	})
	if err != nil {
		return fmt.Errorf("create unload excel service: %w", err)
	}
	if err = runs.Heartbeat(ctx, workerProcessName, workerID); err != nil {
		return err
	}
	var workers sync.WaitGroup
	startWorker := func(work func()) {
		workers.Go(func() {
			work()
		})
	}
	startWorker(func() { workerHeartbeatLoop(ctx, runs, workerID) })
	startWorker(func() { runUnloadRequestsLoop(ctx, unloadLoopInterval, unloadSvc) })

	logger.Info(ctx, "Starting contract sync worker", slog.String("worker_id", workerID))

	startWorker(func() {
		runSyncPipelineLoop(
			ctx,
			workerLoopInterval,
			"contract_chunks",
			func(ctx context.Context) (int, error) {
				return svc.ProcessContractChunksOnce(ctx, workerID)
			},
		)
	})
	startWorker(func() {
		runSyncPipelineLoop(
			ctx,
			workerLoopInterval,
			"archival_tasks",
			func(ctx context.Context) (int, error) {
				return svc.ProcessArchivalContractSyncTasksOnce(ctx, workerID)
			},
		)
	})
	startWorker(func() {
		runSyncPipelineLoop(
			ctx,
			workerLoopInterval,
			"tender_jobs",
			func(ctx context.Context) (int, error) {
				return svc.ProcessTenderParticipantsOnce(ctx, workerID)
			},
		)
	})

	<-ctx.Done()
	workers.Wait()
	return nil
}

func workerHeartbeatLoop(
	ctx context.Context,
	runs *scheduledrunrepo.Repository,
	workerID string,
) {
	ticker := time.NewTicker(processHeartbeatPeriod)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := runs.Heartbeat(ctx, workerProcessName, workerID); err != nil {
				logger.Error(ctx, "Sync worker heartbeat failed", logger.WithError(err))
			}
		}
	}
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
	procurementClient contractservice.ProcurementClient,
) *syncpipelineservice.Service {
	contractService := contractservice.NewIngestionService(
		contractrepo.NewRepository(
			queries,
			txSource,
			func(tx pgx.Tx) contractrepo.Queries { return queriesForTx(tx) },
		),
		configRepository,
		procurementClient,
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
		EnvironmentPrefix: "SYNC",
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
