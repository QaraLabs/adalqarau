package cron

import (
	"context"
	"fmt"
	"hash/fnv"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdvisoryQueries interface {
	TryAdvisoryLock(context.Context, int64) (bool, error)
	ReleaseAdvisoryLock(context.Context, int64) (bool, error)
}

type AdvisoryLockManager struct {
	pool       *pgxpool.Pool
	newQueries func(*pgxpool.Conn) AdvisoryQueries
}

type AdvisoryLock struct {
	conn    *pgxpool.Conn
	queries AdvisoryQueries
	jobName string
	lockKey int64
}

func NewAdvisoryLockManager(
	pool *pgxpool.Pool,
	newQueries func(*pgxpool.Conn) AdvisoryQueries,
) *AdvisoryLockManager {
	return &AdvisoryLockManager{pool: pool, newQueries: newQueries}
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

	queries := alm.newQueries(conn)
	acquired, err := queries.TryAdvisoryLock(ctx, lockKey)
	if err != nil {
		conn.Release()
		return nil, false, fmt.Errorf("%s: acquire advisory lock for job %s: %w", op, jobName, err)
	}
	if !acquired {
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
		queries: queries,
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

	released, err := l.queries.ReleaseAdvisoryLock(ctx, l.lockKey)
	if err != nil {
		return fmt.Errorf("%s: release advisory lock for job %s: %w", op, l.jobName, err)
	}
	if !released {
		return fmt.Errorf("%s: advisory lock was not held for job %s", op, l.jobName)
	}

	logger.Debug(ctx, "Advisory lock released",
		slog.String("operation", op),
		slog.String("job", l.jobName),
		slog.Int64("lock_key", l.lockKey))
	return nil
}

func (alm *AdvisoryLockManager) hashJobName(jobName string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte("daca_job_lock:" + jobName))
	return int64(h.Sum64())
}
