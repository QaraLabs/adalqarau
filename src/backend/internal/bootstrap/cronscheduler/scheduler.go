package cronscheduler

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronprocess"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/cron"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	robfigcron "github.com/robfig/cron/v3"
)

const (
	schedulerProcessName     = "cron_scheduler"
	processHeartbeatInterval = 30 * time.Second
)

var cronParser = robfigcron.NewParser(
	robfigcron.Second |
		robfigcron.Minute |
		robfigcron.Hour |
		robfigcron.Dom |
		robfigcron.Month |
		robfigcron.Dow |
		robfigcron.Descriptor,
)

// Run composes and serves the cron scheduler until the context is canceled.
func Run(ctx context.Context) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := cronprocess.OpenDatabase(ctx, cfg)
	if err != nil {
		return fmt.Errorf("setup database: %w", err)
	}
	defer pool.Close()

	if err = run(ctx, cfg, pool); err != nil {
		return fmt.Errorf("run cron scheduler: %w", err)
	}
	return nil
}

func run(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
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
	runs := scheduledrunrepo.New(cronprocess.NewQueries(pool))
	instanceID := schedulerInstanceID()
	lastHeartbeat, hasHeartbeat, err := runs.LastHeartbeat(ctx, schedulerProcessName)
	if err != nil {
		return err
	}
	now := time.Now().In(location)

	for _, job := range cronjobs.All(cfg) {
		if err = registerJob(
			ctx,
			scheduler,
			registry,
			runs,
			job,
			lastHeartbeat.In(location),
			now,
			hasHeartbeat,
		); err != nil {
			return err
		}
	}
	if err = runs.Heartbeat(ctx, schedulerProcessName, instanceID); err != nil {
		return err
	}
	heartbeatDone := make(chan struct{})
	go func() {
		defer close(heartbeatDone)
		heartbeatLoop(ctx, runs, instanceID)
	}()

	logger.Info(ctx, "Starting cron scheduler",
		slog.Int("registered_jobs", registry.GetJobsCount()),
		slog.Int("enabled_jobs", registry.GetEnabledJobsCount()))

	scheduler.Start()

	<-ctx.Done()
	stopCtx := scheduler.Stop()
	shutdownTimer := time.NewTimer(gracefulShutdownTimeout(cfg))
	defer shutdownTimer.Stop()
	select {
	case <-stopCtx.Done():
	case <-shutdownTimer.C:
		logger.Warn(ctx, "Cron scheduler shutdown timeout reached")
	}
	<-heartbeatDone

	return nil
}

func registerJob(
	ctx context.Context,
	scheduler *robfigcron.Cron,
	registry *cron.JobRegistry,
	runs *scheduledrunrepo.Repository,
	job cronjobs.Job,
	lastHeartbeat time.Time,
	now time.Time,
	coalesceMissed bool,
) error {
	metadata, err := registry.RegisterJob(ctx, job.Name, nilHandler, job.Config)
	if err != nil {
		return fmt.Errorf("register cron job %s: %w", job.Name, err)
	}
	if !metadata.Enabled || metadata.Schedule == nil {
		return nil
	}
	maxAttempts := cron.JobMaxAttempts(job.Config)
	if coalesceMissed {
		parsed, parseErr := cronParser.Parse(metadata.Schedule.Original)
		if parseErr != nil {
			return fmt.Errorf("parse cron job %s schedule: %w", job.Name, parseErr)
		}
		if missedOccurrenceDue(parsed, lastHeartbeat, now) {
			if enqueueErr := runs.Enqueue(
				ctx,
				job.Name,
				scheduledOccurrence(now),
				maxAttempts,
			); enqueueErr != nil {
				return enqueueErr
			}
		}
	}

	_, err = scheduler.AddFunc(metadata.Schedule.Original, func() {
		scheduledAt := scheduledOccurrence(time.Now())
		if enqueueErr := runs.Enqueue(
			ctx,
			job.Name,
			scheduledAt,
			maxAttempts,
		); enqueueErr != nil {
			logger.Error(ctx, "Cron job enqueue failed",
				slog.String("job", job.Name),
				logger.WithError(enqueueErr))
		}
	})
	if err != nil {
		return fmt.Errorf("schedule cron job %s: %w", job.Name, err)
	}

	logger.Info(ctx, "Cron job scheduled",
		slog.String("job", job.Name),
		slog.String("schedule", metadata.Schedule.Original))
	return nil
}

func scheduledOccurrence(now time.Time) time.Time {
	return now.UTC().Truncate(time.Minute)
}

func schedulerInstanceID() string {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	return fmt.Sprintf("%s-%d", hostname, os.Getpid())
}

func heartbeatLoop(
	ctx context.Context,
	runs *scheduledrunrepo.Repository,
	instanceID string,
) {
	ticker := time.NewTicker(processHeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := runs.Heartbeat(ctx, schedulerProcessName, instanceID); err != nil {
				logger.Error(ctx, "Cron scheduler heartbeat failed", logger.WithError(err))
			}
		}
	}
}

func missedOccurrenceDue(
	schedule robfigcron.Schedule,
	since time.Time,
	now time.Time,
) bool {
	return !schedule.Next(since).After(now)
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
