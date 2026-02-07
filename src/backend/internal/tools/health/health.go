package health

import (
	"context"
	"errors"
	"fmt"
	"time"

	s3Adapter "github.com/DACA-Project/daca/src/backend/internal/adapter/s3"
	valkeyAdapter "github.com/DACA-Project/daca/src/backend/internal/adapter/valkey"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	"github.com/DACA-Project/daca/src/backend/internal/tools/version"
	"github.com/hellofresh/health-go/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DatabaseTimeout = 5 * time.Second
	S3Timeout       = 10 * time.Second
	ValkeyTimeout   = 5 * time.Second
)

// Checker manages health checks for different components using hellofresh/health-go.
type Checker struct {
	health       *health.Health
	dbPool       *pgxpool.Pool
	s3Adapter    *s3Adapter.Adapter
	valkeyClient *valkeyAdapter.Client
}

// NewChecker creates a new health checker with all components.
func NewChecker(
	dbPool *database.Pool,
	s3Adapter *s3Adapter.Adapter,
	valkeyClient *valkeyAdapter.Client,
) (*Checker, error) {
	h, err := health.New(health.WithComponent(health.Component{
		Name:    "daca-api",
		Version: version.Full(),
	}))
	if err != nil {
		return nil, fmt.Errorf("failed to create health checker: %w", err)
	}

	var pgxPool *pgxpool.Pool
	if dbPool != nil {
		pgxPool = dbPool.Unwrap()
	}

	checker := &Checker{
		health:       h,
		dbPool:       pgxPool,
		s3Adapter:    s3Adapter,
		valkeyClient: valkeyClient,
	}

	// Register health checks
	if err = checker.registerChecks(); err != nil {
		return nil, fmt.Errorf("failed to register health checks: %w", err)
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
	}

	// S3 health check
	if hc.s3Adapter != nil {
		if err := hc.health.Register(health.Config{
			Name:      "s3",
			Timeout:   S3Timeout,
			SkipOnErr: false,
			Check: func(ctx context.Context) error {
				return hc.s3Adapter.HealthCheck(ctx)
			},
		}); err != nil {
			return fmt.Errorf("failed to register s3 check: %w", err)
		}
	}

	// Valkey health check
	if hc.valkeyClient != nil {
		if err := hc.health.Register(health.Config{
			Name:      "valkey",
			Timeout:   ValkeyTimeout,
			SkipOnErr: false,
			Check: func(ctx context.Context) error {
				return hc.valkeyClient.HealthCheck(ctx)
			},
		}); err != nil {
			return fmt.Errorf("failed to register valkey check: %w", err)
		}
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
		logger.WithInt("active_connections", int(stats.AcquiredConns())),
		logger.WithInt("idle_connections", int(stats.IdleConns())),
		logger.WithInt("total_connections", int(stats.TotalConns())))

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
