package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/dbpool"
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
		_, _ = fmt.Fprintf(os.Stderr, "error: load config: %v\n", err)
		os.Exit(1)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := setupDatabase(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, "Database setup error", logger.WithError(err))
	}
	defer pool.Close()

	interruptCtx, cancel := cmdutils.NewInterruptContext()
	defer cancel()

	if err = startUnloadRequestListener(interruptCtx, cfg, pool); err != nil {
		logger.Fatal(ctx, "Start background unload processor error", logger.WithError(err))
	}

	client, err := hatchet.NewClient()
	if err != nil {
		logger.Fatal(ctx, "Create Hatchet client error", logger.WithError(err))
	}

	workflows, err := buildWorkflows(ctx, cfg, pool, client)
	if err != nil {
		logger.Fatal(ctx, "Build Hatchet workflows error", logger.WithError(err))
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
		logger.Fatal(ctx, "Create Hatchet worker error", logger.WithError(err))
	}

	logger.Info(ctx, "Starting Hatchet worker", slog.Int("workflow_count", len(workflows)))

	if err = worker.StartBlocking(interruptCtx); err != nil {
		logger.Fatal(ctx, "Hatchet worker stopped with error", logger.WithError(err))
	}
}

func setupDatabase(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	hostPort := net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	parseConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	parseConfig.MaxConnLifetime = maxConnectionLifetime
	parseConfig.MaxConnIdleTime = maxConnectionIdleTime
	parseConfig.ConnConfig.ConnectTimeout = databaseConnectTimeout
	parseConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	parseConfig.ConnConfig.RuntimeParams["statement_timeout"] = statementTimeout
	parseConfig.ConnConfig.RuntimeParams["lock_timeout"] = lockTimeout
	if err = dbpool.ApplyEnv(parseConfig, dbpool.Options{
		MaxConns:          10,
		HealthCheckPeriod: time.Minute,
	}); err != nil {
		return nil, fmt.Errorf("configure database pool: %w", err)
	}

	pgxPool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	pool := pgxPool
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}
