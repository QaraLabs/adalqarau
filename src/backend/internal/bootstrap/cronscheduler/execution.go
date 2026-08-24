package cronscheduler

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronprocess"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	cronlock "github.com/QaraLabs/adalqarau/src/backend/internal/tools/cron"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	scheduledRunPollInterval = 5 * time.Second
	scheduledRunLease        = 4 * time.Hour
	scheduledRunRetryDelay   = time.Minute
	scheduledRunLockDelay    = 30 * time.Second
	scheduledRunMaxBackoff   = 15 * time.Minute
	scheduledRunCleanupTime  = 10 * time.Second
	leaseHeartbeatInterval   = 30 * time.Second
)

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
	return lock, true, nil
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

func runScheduledRunsLoop(
	ctx context.Context,
	cfg *config.Config,
	runs scheduledRunRepository,
	deps cronjobs.Dependencies,
	lockManager scheduledRunLock,
	workerID string,
) {
	workerCount := cfg.Cron.Scheduler.MaxConcurrentJobs
	if workerCount <= 0 {
		workerCount = 1
	}
	var workers sync.WaitGroup
	for range workerCount {
		workers.Go(func() {
			runScheduledRunWorker(ctx, cfg, runs, deps, lockManager, workerID)
		})
	}
	workers.Wait()
}

func runScheduledRunWorker(
	ctx context.Context,
	cfg *config.Config,
	runs scheduledRunRepository,
	deps cronjobs.Dependencies,
	lockManager scheduledRunLock,
	workerID string,
) {
	ticker := time.NewTicker(scheduledRunPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := runScheduledRunOnce(ctx, cfg, runs, deps, lockManager, workerID); err != nil {
				logger.Error(ctx, "scheduled runs loop failed", logger.WithError(err))
			}
		}
	}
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
	if err != nil || !acquired {
		deferErr := persistScheduledRun(ctx, func(cleanupCtx context.Context) error {
			return runs.Defer(cleanupCtx, run, scheduledRunLockDelay)
		})
		return 0, errors.Join(err, deferErr)
	}
	defer func() {
		if releaseErr := lock.Release(context.Background()); releaseErr != nil {
			logger.Error(context.Background(), "Scheduled run lock release failed",
				slog.String("job", run.JobName), logger.WithError(releaseErr))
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

func persistScheduledRun(ctx context.Context, persist func(context.Context) error) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), scheduledRunCleanupTime)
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
					slog.Int64("run_id", run.ID), logger.WithError(err))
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
	return min(scheduledRunRetryDelay<<(attempt-1), scheduledRunMaxBackoff)
}
