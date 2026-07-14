package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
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
	robfigcron "github.com/robfig/cron/v3"
)

const (
	maxConnectionLifetime  = 30 * time.Minute
	maxConnectionIdleTime  = 5 * time.Minute
	databaseConnectTimeout = 10 * time.Second
	statementTimeout       = "190min"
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

	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err = run(runCtx, cfg, pool); err != nil {
		logger.Fatal(ctx, "Cron scheduler stopped with error", logger.WithError(err))
	}
}

func run(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	location, err := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		return fmt.Errorf("load scheduler timezone: %w", err)
	}

	registry := cron.NewJobRegistry()
	scheduler := robfigcron.New(
		robfigcron.WithLocation(location),
		robfigcron.WithParser(robfigcron.NewParser(
			robfigcron.Second|
				robfigcron.Minute|
				robfigcron.Hour|
				robfigcron.Dom|
				robfigcron.Month|
				robfigcron.Dow|
				robfigcron.Descriptor,
		)),
	)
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
	semaphore := make(chan struct{}, maxConcurrentJobs(cfg))

	for _, job := range cronjobs.All(cfg) {
		if err = registerJob(ctx, cfg, deps, scheduler, registry, lockManager, semaphore, job); err != nil {
			return err
		}
	}

	logger.Info(ctx, "Starting cron scheduler",
		slog.Int("registered_jobs", registry.GetJobsCount()),
		slog.Int("enabled_jobs", registry.GetEnabledJobsCount()),
		slog.Int("max_concurrent_jobs", cap(semaphore)))

	scheduler.Start()
	defer scheduler.Stop()

	<-ctx.Done()
	stopCtx := scheduler.Stop()
	select {
	case <-stopCtx.Done():
	case <-time.After(gracefulShutdownTimeout(cfg)):
		logger.Warn(ctx, "Cron scheduler shutdown timeout reached")
	}

	return nil
}

func registerJob(
	ctx context.Context,
	cfg *config.Config,
	deps cronjobs.Dependencies,
	scheduler *robfigcron.Cron,
	registry *cron.JobRegistry,
	lockManager *cron.AdvisoryLockManager,
	semaphore chan struct{},
	job cronjobs.Job,
) error {
	metadata, err := registry.RegisterJob(ctx, job.Name, nilHandler, job.Config)
	if err != nil {
		return fmt.Errorf("register cron job %s: %w", job.Name, err)
	}
	if !metadata.Enabled || metadata.Schedule == nil {
		return nil
	}

	_, err = scheduler.AddFunc(metadata.Schedule.WithJitter, func() {
		runJob(ctx, cfg, deps, lockManager, semaphore, job)
	})
	if err != nil {
		return fmt.Errorf("schedule cron job %s: %w", job.Name, err)
	}

	logger.Info(ctx, "Cron job scheduled",
		slog.String("job", job.Name),
		slog.String("schedule", metadata.Schedule.WithJitter),
		slog.String("timezone", cfg.Cron.Scheduler.Timezone))
	return nil
}

func runJob(
	ctx context.Context,
	cfg *config.Config,
	deps cronjobs.Dependencies,
	lockManager *cron.AdvisoryLockManager,
	semaphore chan struct{},
	job cronjobs.Job,
) {
	select {
	case semaphore <- struct{}{}:
		defer func() {
			<-semaphore
		}()
	default:
		logger.Warn(ctx, "Cron job skipped because global concurrency limit is reached",
			slog.String("job", job.Name),
			slog.Int("max_concurrent_jobs", cap(semaphore)))
		return
	}

	lock, acquired, err := lockManager.TryAcquireJobLock(ctx, job.Name)
	if err != nil {
		logger.Error(ctx, "Cron job lock acquisition failed",
			slog.String("job", job.Name),
			logger.WithError(err))
		return
	}
	if !acquired {
		logger.Warn(ctx, "Cron job skipped because lock is held",
			slog.String("job", job.Name))
		return
	}
	defer func() {
		if releaseErr := lock.Release(context.Background()); releaseErr != nil {
			logger.Error(ctx, "Cron job lock release failed",
				slog.String("job", job.Name),
				logger.WithError(releaseErr))
		}
	}()

	start := time.Now()
	jobCtx, cancel := context.WithTimeout(ctx, jobTimeout(job.Config))
	defer cancel()

	logger.Info(ctx, "Cron job started", slog.String("job", job.Name))
	if err = job.Handler(jobCtx, cfg, deps); err != nil {
		logger.Error(ctx, "Cron job failed",
			slog.String("job", job.Name),
			slog.String("duration", time.Since(start).String()),
			logger.WithError(err))
		return
	}

	logger.Info(ctx, "Cron job completed",
		slog.String("job", job.Name),
		slog.String("duration", time.Since(start).String()))
}

func nilHandler(context.Context, *config.Config, *pgxpool.Pool) {
}

func jobTimeout(jobConfig config.JobConfig) time.Duration {
	timeout, err := time.ParseDuration(cron.JobTimeout(jobConfig))
	if err != nil || timeout <= 0 {
		return 24 * time.Hour
	}
	return timeout
}

func gracefulShutdownTimeout(cfg *config.Config) time.Duration {
	timeout, err := time.ParseDuration(cfg.Cron.Scheduler.GracefulShutdownTimeout)
	if err != nil || timeout <= 0 {
		return 30 * time.Second
	}
	return timeout
}

func maxConcurrentJobs(cfg *config.Config) int {
	if cfg.Cron.Scheduler.MaxConcurrentJobs <= 0 {
		return 1
	}
	return cfg.Cron.Scheduler.MaxConcurrentJobs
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
