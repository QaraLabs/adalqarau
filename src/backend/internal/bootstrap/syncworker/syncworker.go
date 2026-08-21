package syncworker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronprocess"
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
	cronlock "github.com/QaraLabs/adalqarau/src/backend/internal/tools/cron"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxConnectionLifetime      = 30 * time.Minute
	maxConnectionIdleTime      = 5 * time.Minute
	databaseConnectTimeout     = 10 * time.Second
	statementTimeout           = "170min"
	lockTimeout                = "10min"
	workerLoopInterval         = 5 * time.Second
	unloadLoopInterval         = 5 * time.Second
	scheduledRunLease          = 4 * time.Hour
	scheduledRunRetryDelay     = time.Minute
	scheduledRunLockDelay      = 30 * time.Second
	scheduledRunMaxBackoff     = 15 * time.Minute
	scheduledRunCleanupTimeout = 10 * time.Second
	leaseHeartbeatInterval     = 30 * time.Second
	workerProcessName          = "sync_worker"
	processHeartbeatInterval   = 30 * time.Second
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
	svc := newSyncPipelineService(pool, configRepository, queries, queriesForTx)
	unloadSvc, err := unloadexcelbootstrap.BuildService(ctx, cfg, unloadexcelbootstrap.Dependencies{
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
		workers.Add(1)
		go func() {
			defer workers.Done()
			work()
		}()
	}
	startWorker(func() { workerHeartbeatLoop(ctx, runs, workerID) })
	startWorker(func() { runUnloadRequestsLoop(ctx, unloadLoopInterval, unloadSvc) })
	cronDeps, lockManager := cronprocess.Dependencies(pool)
	startWorker(func() {
		runScheduledRunsLoop(
			ctx,
			cfg,
			runs,
			cronDeps,
			scheduledRunLockAdapter{lockManager},
			workerID,
		)
	})

	logger.Info(ctx, "Starting contract sync worker", slog.String("worker_id", workerID))

	startWorker(func() {
		runSyncPipelineLoop(
			ctx,
			workerLoopInterval,
			"contract_chunks",
			func(ctx context.Context) (int, error) {
				return svc.ProcessContractChunksOnce(ctx, *cfg, workerID)
			},
		)
	})
	startWorker(func() {
		runSyncPipelineLoop(
			ctx,
			workerLoopInterval,
			"archival_tasks",
			func(ctx context.Context) (int, error) {
				return svc.ProcessArchivalContractSyncTasksOnce(ctx, *cfg, workerID)
			},
		)
	})
	startWorker(func() {
		runSyncPipelineLoop(
			ctx,
			workerLoopInterval,
			"tender_jobs",
			func(ctx context.Context) (int, error) {
				return svc.ProcessTenderParticipantsOnce(ctx, *cfg, workerID)
			},
		)
	})

	<-ctx.Done()
	workers.Wait()
	return nil
}

func runScheduledRunsLoop(
	ctx context.Context,
	cfg *config.Config,
	runs scheduledRunRepository,
	deps cronjobs.Dependencies,
	lockManager scheduledRunLock,
	workerID string,
) {
	runSyncPipelineLoop(ctx, workerLoopInterval, "scheduled_runs", func(ctx context.Context) (int, error) {
		return runScheduledRunOnce(ctx, cfg, runs, deps, lockManager, workerID)
	})
}

type advisoryJobLock interface {
	Release(context.Context) error
}

type scheduledRunLockAdapter struct {
	*cronlock.AdvisoryLockManager
}

func (a scheduledRunLockAdapter) TryAcquireJobLock(
	ctx context.Context,
	jobName string,
) (advisoryJobLock, bool, error) {
	lock, acquired, err := a.AdvisoryLockManager.TryAcquireJobLock(ctx, jobName)
	if err != nil || !acquired {
		return nil, acquired, err
	}
	return lock, acquired, nil
}

type scheduledRunLock interface {
	TryAcquireJobLock(context.Context, string) (advisoryJobLock, bool, error)
}

type scheduledRunRepository interface {
	Claim(context.Context, string, time.Duration) (scheduledrunrepo.Run, bool, error)
	Complete(context.Context, scheduledrunrepo.Run) error
	ExtendLease(context.Context, scheduledrunrepo.Run, time.Duration) error
	FailPermanent(context.Context, scheduledrunrepo.Run, error) error
	Fail(context.Context, scheduledrunrepo.Run, error, time.Duration) error
	Defer(context.Context, scheduledrunrepo.Run, time.Duration) error
}

func runScheduledRunOnce(
	ctx context.Context,
	cfg *config.Config,
	runs scheduledRunRepository,
	deps cronjobs.Dependencies,
	lockManager scheduledRunLock,
	workerID string,
) (int, error) {
	run, claimed, err := runs.Claim(ctx, workerID, scheduledRunLease)
	if err != nil || !claimed {
		return 0, err
	}

	lock, acquired, err := lockManager.TryAcquireJobLock(ctx, run.JobName)
	if err != nil {
		deferErr := persistScheduledRun(ctx, func(cleanupCtx context.Context) error {
			return runs.Defer(cleanupCtx, run, scheduledRunLockDelay)
		})
		if deferErr != nil {
			return 0, fmt.Errorf(
				"acquire scheduled run lock: %w",
				errors.Join(err, deferErr),
			)
		}
		return 0, fmt.Errorf("acquire scheduled run lock: %w", err)
	}
	if !acquired {
		logger.Debug(ctx, "Scheduled run lock not acquired; skipping duplicate cron execution",
			slog.String("job", run.JobName),
			slog.Int64("run_id", run.ID),
			slog.String("worker", workerID))
		return 0, persistScheduledRun(ctx, func(cleanupCtx context.Context) error {
			return runs.Defer(cleanupCtx, run, scheduledRunLockDelay)
		})
	}
	defer func() {
		if releaseErr := lock.Release(context.Background()); releaseErr != nil {
			logger.Error(context.Background(), "Scheduled run lock release failed",
				slog.String("job", run.JobName),
				logger.WithError(releaseErr))
		}
	}()

	job, err := cronjobs.Find(cfg, run.JobName)
	if err != nil {
		return 1, persistScheduledRun(ctx, func(cleanupCtx context.Context) error {
			return runs.FailPermanent(cleanupCtx, run, err)
		})
	}

	jobCtx, cancel := context.WithTimeout(ctx, cronprocess.JobTimeout(job.Config))
	leaseDone := make(chan struct{})
	go extendLeaseLoop(jobCtx, runs, run, leaseDone)
	runErr := job.Handler(jobCtx, cfg, deps)
	cancel()
	<-leaseDone
	if runErr != nil {
		return 1, persistScheduledRun(ctx, func(cleanupCtx context.Context) error {
			return runs.Fail(cleanupCtx, run, runErr, scheduledRunBackoff(run.Attempts))
		})
	}
	return 1, persistScheduledRun(ctx, func(cleanupCtx context.Context) error {
		return runs.Complete(cleanupCtx, run)
	})
}

func persistScheduledRun(
	ctx context.Context,
	persist func(context.Context) error,
) error {
	cleanupCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		scheduledRunCleanupTimeout,
	)
	defer cancel()
	return persist(cleanupCtx)
}

func extendLeaseLoop(
	ctx context.Context,
	runs scheduledRunRepository,
	run scheduledrunrepo.Run,
	done chan<- struct{},
) {
	defer close(done)
	ticker := time.NewTicker(leaseHeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := runs.ExtendLease(ctx, run, scheduledRunLease); err != nil {
				logger.Error(ctx, "Scheduled run lease heartbeat failed",
					slog.Int64("run_id", run.ID),
					logger.WithError(err))
				return
			}
		}
	}
}

func scheduledRunBackoff(attempt int) time.Duration {
	if attempt <= 1 {
		return scheduledRunRetryDelay
	}
	if attempt >= 5 {
		return scheduledRunMaxBackoff
	}
	delay := scheduledRunRetryDelay << (attempt - 1)
	if delay > scheduledRunMaxBackoff {
		return scheduledRunMaxBackoff
	}
	return delay
}

func workerHeartbeatLoop(
	ctx context.Context,
	runs *scheduledrunrepo.Repository,
	workerID string,
) {
	ticker := time.NewTicker(processHeartbeatInterval)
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
