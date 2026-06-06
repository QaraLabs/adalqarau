package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/hatchet-dev/hatchet/pkg/cmdutils"
	hatchet "github.com/hatchet-dev/hatchet/sdks/go"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxConnectionLifetime  = 30 * time.Minute
	maxConnectionIdleTime  = 5 * time.Minute
	databaseConnectTimeout = 10 * time.Second
	statementTimeout       = "170min"
	lockTimeout            = "10min"
)

func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool := setupDatabase(ctx, cfg)
	defer pool.Close()

	interruptCtx, cancel := cmdutils.NewInterruptContext()
	defer cancel()

	if err = startUnloadRequestListener(interruptCtx, cfg, pool); err != nil {
		logger.Fatal(ctx, "Failed to start background unload processor", logger.WithError(err))
	}

	client, err := hatchet.NewClient()
	if err != nil {
		logger.Fatal(ctx, "Failed to create Hatchet client", logger.WithError(err))
	}

	workflows, err := buildWorkflows(ctx, cfg, pool, client)
	if err != nil {
		logger.Fatal(ctx, "Failed to build Hatchet workflows", logger.WithError(err))
	}
	if len(workflows) == 0 {
		logger.Fatal(ctx, "No Hatchet workflows enabled")
	}

	worker, err := client.NewWorker(
		"adalqarau-hatchet-worker",
		hatchet.WithWorkflows(workflows...),
		hatchet.WithSlots(max(cfg.Cron.Scheduler.MaxConcurrentJobs, 1)),
	)
	if err != nil {
		logger.Fatal(ctx, "Failed to create Hatchet worker", logger.WithError(err))
	}

	logger.Info(ctx, "Starting Hatchet worker", slog.Int("workflow_count", len(workflows)))

	if err = worker.StartBlocking(interruptCtx); err != nil {
		logger.Fatal(ctx, "Hatchet worker stopped with error", logger.WithError(err))
	}
}

func setupDatabase(ctx context.Context, cfg *config.Config) *pgxpool.Pool {
	hostPort := net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	parseConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		logger.Fatal(ctx, "Failed to parse database config", logger.WithError(err))
	}

	parseConfig.MaxConnLifetime = maxConnectionLifetime
	parseConfig.MaxConnIdleTime = maxConnectionIdleTime
	parseConfig.HealthCheckPeriod = time.Minute
	parseConfig.ConnConfig.ConnectTimeout = databaseConnectTimeout
	parseConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	parseConfig.ConnConfig.RuntimeParams["statement_timeout"] = statementTimeout
	parseConfig.ConnConfig.RuntimeParams["lock_timeout"] = lockTimeout

	pgxPool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		logger.Fatal(ctx, "Failed to connect to database", logger.WithError(err))
	}

	pool := pgxPool
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		logger.Fatal(ctx, "Failed to ping database", logger.WithError(err))
	}

	return pool
}
