package cron

import (
	"context"
	"fmt"
	"hash/fnv"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdvisoryLockManager struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

type AdvisoryLock struct {
	conn    *pgxpool.Conn
	tx      pgx.Tx
	jobName string
	lockKey int64
}

func NewAdvisoryLockManager(pool *pgxpool.Pool) *AdvisoryLockManager {
	return &AdvisoryLockManager{
		pool:    pool,
		queries: db.New(pool),
	}
}

func (alm *AdvisoryLockManager) TryAcquireJobLock(
	ctx context.Context,
	jobName string,
) (*AdvisoryLock, bool, error) {
	const op = "cron.AdvisoryLockManager.TryAcquireJobLock"

	lockKey := alm.hashJobName(jobName)
	conn, err := alm.pool.Acquire(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("%s: acquire connection for job %s: %w", op, jobName, err)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		conn.Release()
		return nil, false, fmt.Errorf("%s: begin lock transaction for job %s: %w", op, jobName, err)
	}

	var acquired bool
	if err = tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock($1)", lockKey).
		Scan(&acquired); err != nil {
		_ = tx.Rollback(ctx)
		conn.Release()
		return nil, false, fmt.Errorf("%s: acquire advisory lock for job %s: %w", op, jobName, err)
	}
	if !acquired {
		_ = tx.Rollback(ctx)
		conn.Release()
		logger.Debug(ctx, "Advisory lock not acquired (held by another process)",
			slog.String("operation", op),
			slog.String("job", jobName),
			slog.Int64("lock_key", lockKey))
		return nil, false, nil
	}

	logger.Debug(ctx, "Advisory lock acquired",
		slog.String("operation", op),
		slog.String("job", jobName),
		slog.Int64("lock_key", lockKey))
	return &AdvisoryLock{
		conn:    conn,
		tx:      tx,
		jobName: jobName,
		lockKey: lockKey,
	}, true, nil
}

func (l *AdvisoryLock) Release(ctx context.Context) error {
	const op = "cron.AdvisoryLock.Release"

	if l == nil {
		return nil
	}
	defer l.conn.Release()

	if err := l.tx.Rollback(ctx); err != nil && err != pgx.ErrTxClosed {
		return fmt.Errorf("%s: release advisory lock for job %s: %w", op, l.jobName, err)
	}

	logger.Debug(ctx, "Advisory lock released",
		slog.String("operation", op),
		slog.String("job", l.jobName),
		slog.Int64("lock_key", l.lockKey))
	return nil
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

	held, err := alm.queries.IsAdvisoryLockHeld(ctx, lockKey)
	if err != nil {
		return false, fmt.Errorf("%s: failed to check lock status for job %s: %w", op, jobName, err)
	}

	return held, nil
}
