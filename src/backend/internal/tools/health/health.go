package health

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/version"
	"github.com/hellofresh/health-go/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DatabaseTimeout       = 5 * time.Second
	S3Timeout             = 10 * time.Second
	WorkerTimeout         = 5 * time.Second
	WorkerHeartbeatMaxAge = 2 * time.Minute
)

// Checker manages health checks for different components using hellofresh/health-go.
type Checker struct {
	health    *health.Health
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
	HealthCheck(ctx context.Context) error
}

// NewChecker creates a new health checker with all components.
func NewChecker(
	dbPool *pgxpool.Pool,
	s3Checker S3HealthChecker,
) (*Checker, error) {
	return NewCheckerWithQueries(dbPool, nil, s3Checker)
}

func NewCheckerWithQueries(
	dbPool *pgxpool.Pool,
	queries BackgroundWorkerQueries,
	s3Checker S3HealthChecker,
) (*Checker, error) {
	const op = "health.NewChecker"

	h, err := health.New(health.WithComponent(health.Component{
		Name:    "adalqarau-api",
		Version: version.Full(),
	}))
	if err != nil {
		return nil, fmt.Errorf("%s: failed to create health checker: %w", op, err)
	}

	checker := &Checker{
		health:    h,
		dbPool:    dbPool,
		queries:   queries,
		s3Checker: s3Checker,
	}

	// Register health checks
	if err = checker.registerChecks(); err != nil {
		return nil, fmt.Errorf("%s: failed to register health checks: %w", op, err)
	}

	return checker, nil
}

// registerChecks registers all health checks with the health checker.
func (hc *Checker) registerChecks() error {
	// Database health check
	if hc.dbPool != nil {
		if err := hc.health.Register(health.Config{
			Name:      "database",
			Timeout:   DatabaseTimeout,
			SkipOnErr: false,
			Check: func(ctx context.Context) error {
				return hc.checkDatabase(ctx)
			},
		}); err != nil {
			return fmt.Errorf("failed to register database check: %w", err)
		}
		if hc.queries != nil {
			if err := hc.health.Register(health.Config{
				Name:      "background_workers",
				Timeout:   WorkerTimeout,
				SkipOnErr: false,
				Check:     hc.checkBackgroundWorkers,
			}); err != nil {
				return fmt.Errorf("failed to register background worker check: %w", err)
			}
		}
	}

	// S3 health check
	if hc.s3Checker != nil {
		if err := hc.health.Register(health.Config{
			Name:      "s3",
			Timeout:   S3Timeout,
			SkipOnErr: false,
			Check: func(ctx context.Context) error {
				return hc.s3Checker.HealthCheck(ctx)
			},
		}); err != nil {
			return fmt.Errorf("failed to register s3 check: %w", err)
		}
	}

	return nil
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

// checkDatabase performs database health check.
func (hc *Checker) checkDatabase(ctx context.Context) error {
	if hc.dbPool == nil {
		return errors.New("database pool not initialized")
	}

	// Use built-in postgres checker if we can get a *sql.DB
	// For now, use direct ping
	if err := hc.dbPool.Ping(ctx); err != nil {
		logger.Error(ctx, "Database health check failed", logger.WithError(err))
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Check pool stats for additional health info
	stats := hc.dbPool.Stat()
	logger.Debug(ctx, "Database health check passed",
		slog.Int("active_connections", int(stats.AcquiredConns())),
		slog.Int("idle_connections", int(stats.IdleConns())),
		slog.Int("total_connections", int(stats.TotalConns())))

	return nil
}

// GetHealth returns the health instance for HTTP handler registration.
func (hc *Checker) GetHealth() *health.Health {
	return hc.health
}

// CheckHealth performs comprehensive health check and returns the result.
func (hc *Checker) CheckHealth(ctx context.Context) map[string]interface{} {
	result := hc.health.Measure(ctx)
	return map[string]interface{}{
		"status":    result.Status,
		"timestamp": result.Timestamp,
		"failures":  result.Failures,
		"system":    result.System,
		"component": result.Component,
	}
}

// CheckReadiness performs readiness check (same as health check for now).
func (hc *Checker) CheckReadiness(ctx context.Context) map[string]interface{} {
	return hc.CheckHealth(ctx)
}

// CheckLiveness performs liveness check (basic application health).
func (hc *Checker) CheckLiveness(_ context.Context) map[string]interface{} {
	return map[string]interface{}{
		"status":    "UP",
		"timestamp": time.Now(),
		"message":   "Application is alive",
	}
}

// Backward compatibility types and functions

// Status represents the health status of a component (for backward compatibility).
type Status string

// ComponentHealth represents the health of a single component (for backward compatibility).
type ComponentHealth struct {
	Status    Status    `json:"status"`
	Message   string    `json:"message,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Duration  string    `json:"duration,omitempty"`
}

// OverallHealth represents the overall health of the application (for backward compatibility).
type OverallHealth struct {
	Status     Status                     `json:"status"`
	Timestamp  time.Time                  `json:"timestamp"`
	Components map[string]ComponentHealth `json:"components"`
	Summary    string                     `json:"summary,omitempty"`
}
