package health

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/version"
)

const (
	DatabaseTimeout       = 5 * time.Second
	S3Timeout             = 10 * time.Second
	WorkerTimeout         = 5 * time.Second
	WorkerHeartbeatMaxAge = 2 * time.Minute

	statusOK          = "OK"
	statusUnavailable = "Unavailable"
)

type healthCheck struct {
	name    string
	timeout time.Duration
	run     func(context.Context) error
}

type component struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Checker runs the dependency checks used by the health and readiness endpoints.
type Checker struct {
	dbPool    *pgxpool.Pool
	queries   BackgroundWorkerQueries
	s3Checker S3HealthChecker
}

type BackgroundWorkerQueries interface {
	CountFreshOperationalProcessHeartbeats(
		context.Context,
		db.CountFreshOperationalProcessHeartbeatsParams,
	) (db.CountFreshOperationalProcessHeartbeatsRow, error)
}

type S3HealthChecker interface {
	HealthCheck(context.Context) error
}

func NewChecker(dbPool *pgxpool.Pool, s3Checker S3HealthChecker) *Checker {
	return NewCheckerWithQueries(dbPool, nil, s3Checker)
}

func NewCheckerWithQueries(
	dbPool *pgxpool.Pool,
	queries BackgroundWorkerQueries,
	s3Checker S3HealthChecker,
) *Checker {
	return &Checker{
		dbPool:    dbPool,
		queries:   queries,
		s3Checker: s3Checker,
	}
}

func (hc *Checker) CheckHealth(ctx context.Context) map[string]any {
	checks := hc.checks()
	failures := make(map[string]string)

	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)
	for _, check := range checks {
		wg.Go(func() {
			checkCtx, cancel := context.WithTimeout(ctx, check.timeout)
			defer cancel()

			if err := check.run(checkCtx); err != nil {
				mu.Lock()
				failures[check.name] = err.Error()
				mu.Unlock()
			}
		})
	}
	wg.Wait()

	status := statusOK
	if len(failures) > 0 {
		status = statusUnavailable
	}
	return map[string]any{
		"status":    status,
		"timestamp": time.Now(),
		"failures":  failures,
		"system":    nil,
		"component": component{Name: "adalqarau-api", Version: version.Full()},
	}
}

func (hc *Checker) CheckReadiness(ctx context.Context) map[string]any {
	return hc.CheckHealth(ctx)
}

func (*Checker) CheckLiveness(context.Context) map[string]any {
	return map[string]any{
		"status":    "UP",
		"timestamp": time.Now(),
		"message":   "Application is alive",
	}
}

func (hc *Checker) checks() []healthCheck {
	checks := make([]healthCheck, 0, 3)
	if hc.dbPool != nil {
		checks = append(checks, healthCheck{
			name:    "database",
			timeout: DatabaseTimeout,
			run:     hc.checkDatabase,
		})
		if hc.queries != nil {
			checks = append(checks, healthCheck{
				name:    "background_workers",
				timeout: WorkerTimeout,
				run:     hc.checkBackgroundWorkers,
			})
		}
	}
	if hc.s3Checker != nil {
		checks = append(checks, healthCheck{
			name:    "s3",
			timeout: S3Timeout,
			run:     hc.s3Checker.HealthCheck,
		})
	}
	return checks
}

func (hc *Checker) checkBackgroundWorkers(ctx context.Context) error {
	const expectedProcesses = 2
	counts, err := hc.queries.CountFreshOperationalProcessHeartbeats(
		ctx,
		db.CountFreshOperationalProcessHeartbeatsParams{
			MaxAgeSeconds: int32(WorkerHeartbeatMaxAge.Seconds()),
			ProcessNames:  []string{"cron_scheduler", "sync_worker"},
		},
	)
	if err != nil {
		return fmt.Errorf("query background worker heartbeats: %w", err)
	}
	if counts.Total != expectedProcesses || counts.Fresh != expectedProcesses {
		return fmt.Errorf(
			"background process heartbeats fresh %d/%d",
			counts.Fresh,
			expectedProcesses,
		)
	}
	return nil
}

func (hc *Checker) checkDatabase(ctx context.Context) error {
	if hc.dbPool == nil {
		return errors.New("database pool not initialized")
	}
	if err := hc.dbPool.Ping(ctx); err != nil {
		logger.Error(ctx, "Database health check failed", logger.WithError(err))
		return fmt.Errorf("database ping: %w", err)
	}

	stats := hc.dbPool.Stat()
	logger.Debug(ctx, "Database health check passed",
		slog.Int("active_connections", int(stats.AcquiredConns())),
		slog.Int("idle_connections", int(stats.IdleConns())),
		slog.Int("total_connections", int(stats.TotalConns())))
	return nil
}
