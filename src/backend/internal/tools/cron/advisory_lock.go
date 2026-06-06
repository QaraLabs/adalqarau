package cron

import (
	"context"
	"fmt"
	"hash/fnv"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdvisoryLockManager struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewAdvisoryLockManager(pool *pgxpool.Pool) *AdvisoryLockManager {
	return &AdvisoryLockManager{pool: pool, queries: db.New(pool)}
}

func (alm *AdvisoryLockManager) TryAcquireLock(ctx context.Context, jobName string) (bool, error) {
	const op = "cron.AdvisoryLockManager.TryAcquireLock"

	lockKey := alm.hashJobName(jobName)

	acquired, err := alm.queries.TryAdvisoryLock(ctx, lockKey)
	if err != nil {
		return false, fmt.Errorf(
			"%s: failed to acquire advisory lock for job %s: %w",
			op,
			jobName,
			err,
		)
	}

	if acquired {
		logger.Debug(ctx, "Advisory lock acquired",
			slog.String("operation", op),
			slog.String("job", jobName),
			slog.Int64("lock_key", lockKey))
	} else {
		logger.Debug(ctx, "Advisory lock not acquired (held by another process)",
			slog.String("operation", op),
			slog.String("job", jobName),
			slog.Int64("lock_key", lockKey))
	}

	return acquired, nil
}

func (alm *AdvisoryLockManager) ReleaseLock(ctx context.Context, jobName string) error {
	const op = "cron.AdvisoryLockManager.ReleaseLock"

	lockKey := alm.hashJobName(jobName)

	released, err := alm.queries.ReleaseAdvisoryLock(ctx, lockKey)
	if err != nil {
		return fmt.Errorf("%s: failed to release advisory lock for job %s: %w", op, jobName, err)
	}

	if released {
		logger.Debug(ctx, "Advisory lock released",
			slog.String("operation", op),
			slog.String("job", jobName),
			slog.Int64("lock_key", lockKey))
	} else {
		logger.Warn(ctx, "Advisory lock was not held by this session",
			slog.String("operation", op),
			slog.String("job", jobName),
			slog.Int64("lock_key", lockKey))
	}

	return nil
}

func (alm *AdvisoryLockManager) TryAcquireXactLock(
	ctx context.Context,
	jobName string,
) (bool, error) {
	const op = "cron.AdvisoryLockManager.TryAcquireXactLock"

	lockKey := alm.hashJobName(jobName)

	acquired, err := alm.queries.TryAdvisoryXactLock(ctx, lockKey)
	if err != nil {
		return false, fmt.Errorf(
			"%s: failed to acquire xact advisory lock for job %s: %w",
			op,
			jobName,
			err,
		)
	}

	return acquired, nil
}

func (alm *AdvisoryLockManager) hashJobName(jobName string) int64 {
	h := fnv.New64a()
	h.Write([]byte("daca_job_lock:" + jobName))
	return int64(h.Sum64())
}

func (alm *AdvisoryLockManager) IsLockHeld(ctx context.Context, jobName string) (bool, error) {
	const op = "cron.AdvisoryLockManager.IsLockHeld"

	lockKey := alm.hashJobName(jobName)

	var count int
	err := alm.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM pg_locks
		WHERE locktype = 'advisory'
		AND classid = ($1 >> 32)::int
		AND objid = ($1 & 4294967295)::int
	`, lockKey).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("%s: failed to check lock status for job %s: %w", op, jobName, err)
	}

	return count > 0, nil
}
