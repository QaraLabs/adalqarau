package cron

import (
	"context"
	"fmt"
	"hash/fnv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AdvisoryLockManager manages PostgreSQL advisory locks for distributed job coordination.
type AdvisoryLockManager struct {
	pool *pgxpool.Pool
}

// NewAdvisoryLockManager creates a new advisory lock manager.
func NewAdvisoryLockManager(pool *pgxpool.Pool) *AdvisoryLockManager {
	return &AdvisoryLockManager{pool: pool}
}

// TryAcquireLock attempts to acquire an advisory lock for a job.
// Returns true if the lock was acquired, false if another process holds it.
// The lock is session-level and will be released when the connection is closed
// or when ReleaseLock is called.
func (alm *AdvisoryLockManager) TryAcquireLock(ctx context.Context, jobName string) (bool, error) {
	lockKey := alm.hashJobName(jobName)

	var acquired bool
	err := alm.pool.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", lockKey).Scan(&acquired)
	if err != nil {
		return false, fmt.Errorf("failed to acquire advisory lock for job %s: %w", jobName, err)
	}

	if acquired {
		logger.Debug(ctx, "Advisory lock acquired",
			logger.WithString("job", jobName),
			logger.WithInt64("lock_key", lockKey))
	} else {
		logger.Debug(ctx, "Advisory lock not acquired (held by another process)",
			logger.WithString("job", jobName),
			logger.WithInt64("lock_key", lockKey))
	}

	return acquired, nil
}

// ReleaseLock releases an advisory lock for a job.
func (alm *AdvisoryLockManager) ReleaseLock(ctx context.Context, jobName string) error {
	lockKey := alm.hashJobName(jobName)

	var released bool
	err := alm.pool.QueryRow(ctx, "SELECT pg_advisory_unlock($1)", lockKey).Scan(&released)
	if err != nil {
		return fmt.Errorf("failed to release advisory lock for job %s: %w", jobName, err)
	}

	if released {
		logger.Debug(ctx, "Advisory lock released",
			logger.WithString("job", jobName),
			logger.WithInt64("lock_key", lockKey))
	} else {
		logger.Warn(ctx, "Advisory lock was not held by this session",
			logger.WithString("job", jobName),
			logger.WithInt64("lock_key", lockKey))
	}

	return nil
}

// TryAcquireXactLock attempts to acquire a transaction-scoped advisory lock.
// The lock is automatically released when the transaction ends.
// Use this for short-lived locks within a transaction.
func (alm *AdvisoryLockManager) TryAcquireXactLock(
	ctx context.Context,
	jobName string,
) (bool, error) {
	lockKey := alm.hashJobName(jobName)

	var acquired bool
	err := alm.pool.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock($1)", lockKey).Scan(&acquired)
	if err != nil {
		return false, fmt.Errorf(
			"failed to acquire xact advisory lock for job %s: %w",
			jobName,
			err,
		)
	}

	return acquired, nil
}

// hashJobName generates a consistent int64 hash for a job name.
// PostgreSQL advisory locks use bigint keys.
func (alm *AdvisoryLockManager) hashJobName(jobName string) int64 {
	h := fnv.New64a()
	h.Write([]byte("daca_job_lock:" + jobName))
	return int64(h.Sum64())
}

// IsLockHeld checks if a lock is currently held for a job (by any session).
// Note: This is an informational query and subject to race conditions.
func (alm *AdvisoryLockManager) IsLockHeld(ctx context.Context, jobName string) (bool, error) {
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
		return false, fmt.Errorf("failed to check lock status for job %s: %w", jobName, err)
	}

	return count > 0, nil
}
