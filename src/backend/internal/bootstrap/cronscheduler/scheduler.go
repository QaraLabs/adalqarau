package cronscheduler

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronprocess"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/cron"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/e2elifecycle"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	robfigcron "github.com/robfig/cron/v3"
)

func Main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "error: load config: %v\n", err)
		os.Exit(1)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := cronprocess.OpenDatabase(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, "Database setup error", logger.WithError(err))
	}
	defer pool.Close()
	e2eLifecyclePool, err := e2elifecycle.OpenConfiguredPool(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, "E2E lifecycle database setup error", logger.WithError(err))
	}
	if e2eLifecyclePool != nil {
		defer e2eLifecyclePool.Close()
	}

	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err = run(runCtx, cfg, pool, e2eLifecyclePool); err != nil {
		logger.Fatal(ctx, "Cron scheduler stopped with error", logger.WithError(err))
	}
}

func run(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
	e2eLifecyclePool *pgxpool.Pool,
) error {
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
	deps, lockManager := cronprocess.Dependencies(pool, e2eLifecyclePool)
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
	jobCtx, cancel := context.WithTimeout(ctx, cronprocess.JobTimeout(job.Config))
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
