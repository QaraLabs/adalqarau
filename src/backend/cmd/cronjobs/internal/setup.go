package internal

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/DACA-Project/daca/src/backend/config"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// MaxConnectionLifetime defines the maximum lifetime for database connections.
	MaxConnectionLifetime = 30 * time.Minute
	// MaxConnectionIdleTime defines the maximum idle time for database connections.
	MaxConnectionIdleTime = 5 * time.Minute
	// DatabaseConnectTimeout defines the timeout for database connection attempts.
	DatabaseConnectTimeout = 10 * time.Second
)

// Dependencies holds all application dependencies.
type Dependencies struct {
	Ctx       context.Context
	Cancel    context.CancelFunc
	Config    *config.Config
	Pool      *database.Pool
	Scheduler *SchedulerWrapper
}

// InitializeApp loads configuration and initializes the logger.
func InitializeApp() *config.Config {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}
	return cfg
}

// SetupDatabase initializes the database connection pool.
func SetupDatabase(ctx context.Context, cfg *config.Config) *database.Pool {
	hostPort := net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	parseConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		logger.Fatalf(ctx, "Failed to parse database config: %v", err)
	}

	parseConfig.MaxConnLifetime = MaxConnectionLifetime
	parseConfig.MaxConnIdleTime = MaxConnectionIdleTime
	parseConfig.HealthCheckPeriod = 1 * time.Minute
	parseConfig.ConnConfig.ConnectTimeout = DatabaseConnectTimeout
	parseConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		logger.Fatalf(ctx, "Failed to connect to database: %v", err)
	}

	if pingErr := pool.Ping(ctx); pingErr != nil {
		pool.Close()
		logger.Fatalf(ctx, "Failed to ping database: %v", pingErr)
	}

	logger.Info(ctx, "Database connection established")
	return database.NewPool(pool)
}

// SetupDependencies initializes all application dependencies.
func SetupDependencies(ctx context.Context, cfg *config.Config) *Dependencies {
	ctx, cancel := context.WithCancel(ctx)

	pool := SetupDatabase(ctx, cfg)
	scheduler := NewSchedulerWrapper(ctx, cfg, pool)

	return &Dependencies{
		Ctx:       ctx,
		Cancel:    cancel,
		Config:    cfg,
		Pool:      pool,
		Scheduler: scheduler,
	}
}
