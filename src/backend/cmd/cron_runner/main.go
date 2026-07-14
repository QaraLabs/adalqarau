package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	cronjobs "github.com/QaraLabs/adalqarau/src/backend/cmd/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/cron"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/dbpool"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxConnectionLifetime  = 30 * time.Minute
	maxConnectionIdleTime  = 5 * time.Minute
	databaseConnectTimeout = 10 * time.Second
	statementTimeout       = "190min"
	lockTimeout            = "10min"
)

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "cron-runner: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var listJobs bool
	flag.BoolVar(&listJobs, "list", false, "list available cron jobs")
	flag.Parse()

	ctx := context.Background()
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	ctx = logger.InitLogger(ctx, cfg.IsLocal())

	if listJobs {
		_, _ = fmt.Fprintln(os.Stdout, strings.Join(cronjobs.Names(cfg), "\n"))
		return nil
	}

	if flag.NArg() != 1 {
		return fmt.Errorf("usage: adalqarau-cron-runner [-list] <job-name>")
	}

	job, err := cronjobs.Find(cfg, flag.Arg(0))
	if err != nil {
		return fmt.Errorf("%w; available jobs: %s", err, strings.Join(cronjobs.Names(cfg), ", "))
	}

	pool, err := setupDatabase(ctx, cfg)
	if err != nil {
		return fmt.Errorf("setup database: %w", err)
	}
	defer pool.Close()

	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	queries := db.New(pool)
	queriesForTx := func(tx pgx.Tx) cronjobs.Queries {
		return db.New(tx)
	}
	advisoryQueries := func(conn *pgxpool.Conn) cron.AdvisoryQueries {
		return db.New(conn)
	}
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	workerID := fmt.Sprintf("%s-%d", hostname, os.Getpid())
	deps := cronjobs.Dependencies{
		TxSource:     pool,
		Queries:      queries,
		QueriesForTx: queriesForTx,
		WorkerID:     workerID,
	}
	lockManager := cron.NewAdvisoryLockManager(pool, advisoryQueries)
	lock, acquired, err := lockManager.TryAcquireJobLock(runCtx, job.Name)
	if err != nil {
		return fmt.Errorf("acquire cron lock: %w", err)
	}
	if !acquired {
		return fmt.Errorf("cron job %q is already running", job.Name)
	}
	defer func() {
		if releaseErr := lock.Release(context.Background()); releaseErr != nil {
			logger.Error(context.Background(), "Cron job lock release failed",
				slog.String("job", job.Name),
				logger.WithError(releaseErr))
		}
	}()

	timeout := jobTimeout(job.Config)
	jobCtx, cancel := context.WithTimeout(runCtx, timeout)
	defer cancel()

	start := time.Now()
	logger.Info(ctx, "Manual cron job started",
		slog.String("job", job.Name),
		slog.String("timeout", timeout.String()))
	if err = job.Handler(jobCtx, cfg, deps); err != nil {
		return fmt.Errorf("run cron job %s: %w", job.Name, err)
	}

	logger.Info(ctx, "Manual cron job completed",
		slog.String("job", job.Name),
		slog.String("duration", time.Since(start).String()))
	return nil
}

func jobTimeout(jobConfig config.JobConfig) time.Duration {
	timeout, err := time.ParseDuration(cron.JobTimeout(jobConfig))
	if err != nil || timeout <= 0 {
		return 24 * time.Hour
	}
	return timeout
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
		MaxConns:          2,
		HealthCheckPeriod: time.Minute,
	}); err != nil {
		return nil, fmt.Errorf("configure database pool: %w", err)
	}

	pgxPool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	if err = pgxPool.Ping(ctx); err != nil {
		pgxPool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pgxPool, nil
}
