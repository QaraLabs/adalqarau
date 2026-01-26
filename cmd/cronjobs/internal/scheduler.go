package internal

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/tools/cron"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// cronFieldCount6 represents the number of fields in a 6-field cron expression (with seconds).
	cronFieldCount6 = 6
	// telemetryRetentionDays defines how long to keep telemetry records.
	telemetryRetentionDays = 30
)

// SchedulerWrapper wraps the gocron scheduler with additional functionality.
type SchedulerWrapper struct {
	scheduler        gocron.Scheduler
	jobRegistry      *cron.JobRegistry
	telemetryManager *cron.JobTelemetryManager
	jobWrapper       *cron.JobWrapper
	ctx              context.Context
	cfg              *config.Config
	pool             *database.Pool
}

// NewSchedulerWrapper creates a new scheduler wrapper with all necessary components.
func NewSchedulerWrapper(
	ctx context.Context,
	cfg *config.Config,
	pool *database.Pool,
) *SchedulerWrapper {
	timezone := parseTimezone(ctx, cfg.Cron.Scheduler.Timezone)

	scheduler, err := gocron.NewScheduler(
		gocron.WithLocation(timezone),
		gocron.WithLimitConcurrentJobs(
			uint(cfg.Cron.Scheduler.MaxConcurrentJobs),
			gocron.LimitModeWait,
		),
	)
	if err != nil {
		logger.Fatalf(ctx, "Failed to create scheduler: %v", err)
	}

	jobRegistry := cron.NewJobRegistry()
	telemetryManager := cron.NewJobTelemetryManager(pool.Unwrap())
	telemetryManager.StartCleanupJob(ctx, telemetryRetentionDays*24*time.Hour)

	failureTracker := NewFailureTracker(ctx, cfg, pool)
	lockManager := cron.NewAdvisoryLockManager(pool.Unwrap())
	jobWrapper := cron.NewJobWrapperWithLockManager(
		cfg.Cron.Scheduler.MaxConcurrentJobs,
		failureTracker,
		lockManager,
	)

	if failureTracker != nil {
		failureTracker.StartPeriodicSummary(ctx)
	}

	if cfg.Cron.Scheduler.EventListeners {
		logger.Info(ctx, "Event listeners enabled for job monitoring")
	}

	return &SchedulerWrapper{
		scheduler:        scheduler,
		jobRegistry:      jobRegistry,
		telemetryManager: telemetryManager,
		jobWrapper:       jobWrapper,
		ctx:              ctx,
		cfg:              cfg,
		pool:             pool,
	}
}

// RegisterAndScheduleJobs registers all jobs and schedules them.
func (sw *SchedulerWrapper) RegisterAndScheduleJobs() {
	jobDefinitions := DefineAllJobs(sw.cfg)

	for _, jobDef := range jobDefinitions {
		sw.registerAndScheduleJob(jobDef)
	}

	if err := sw.jobRegistry.ValidateAllSchedules(); err != nil {
		logger.Error(sw.ctx, "Schedule validation failed", logger.WithError(err))
	}

	logger.Info(sw.ctx, "Job registration and scheduling completed",
		logger.WithInt("total_jobs", sw.jobRegistry.GetJobsCount()),
		logger.WithInt("enabled_jobs", sw.jobRegistry.GetEnabledJobsCount()))
}

func (sw *SchedulerWrapper) registerAndScheduleJob(jobDef JobDefinition) {
	// Capture jobDef.Handler in closure to avoid variable capture issues
	handler := jobDef.Handler
	adapterHandler := func(ctx context.Context, cfg *config.Config, pgxPool *pgxpool.Pool) {
		handler(ctx, cfg, database.NewPool(pgxPool))
	}

	metadata, err := sw.jobRegistry.RegisterJob(sw.ctx, jobDef.Name, adapterHandler, jobDef.Config)
	if err != nil {
		logger.Error(sw.ctx, "Failed to register job",
			logger.WithString("job", jobDef.Name),
			logger.WithError(err))
		return
	}

	if !metadata.Enabled {
		logger.Info(sw.ctx, "Job is disabled, skipping scheduling",
			logger.WithString("job", jobDef.Name))
		return
	}

	wrappedHandler := sw.createTelemetryWrappedHandler(metadata)

	if err = sw.scheduleJob(metadata, wrappedHandler); err != nil {
		logger.Error(sw.ctx, "Failed to schedule job",
			logger.WithString("job", metadata.Name),
			logger.WithError(err))
	}
}

func (sw *SchedulerWrapper) createTelemetryWrappedHandler(
	metadata *cron.JobMetadata,
) func(context.Context, *config.Config, *pgxpool.Pool) {
	wrappedHandler := sw.jobWrapper.WrapJobWithLimits(
		metadata.Name,
		metadata.Handler,
		metadata.Config,
		metadata.Timeout,
	)

	return func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {
		record, err := sw.telemetryManager.StartJobExecution(
			ctx,
			metadata.Name,
			uuid.New().String(),
			map[string]any{
				"timeout": metadata.Timeout.String(),
				"config":  metadata.Config,
			},
		)
		if err != nil {
			logger.Error(ctx, "Failed to start job telemetry tracking",
				logger.WithString("job", metadata.Name),
				logger.WithError(err))
		}

		start := time.Now()
		var jobErr error
		status := cron.JobStatusCompleted

		func() {
			defer func() {
				if r := recover(); r != nil {
					jobErr = fmt.Errorf("job panicked: %v", r)
					status = cron.JobStatusFailed
					panic(r)
				}
			}()
			wrappedHandler(ctx, cfg, pool)
		}()

		if record != nil {
			duration := time.Since(start)
			if err = sw.telemetryManager.CompleteJobExecution(
				ctx, record.ID, status, &duration, jobErr,
			); err != nil {
				logger.Error(ctx, "Failed to complete job telemetry tracking",
					logger.WithString("job", metadata.Name),
					logger.WithError(err))
			}
		}
	}
}

func (sw *SchedulerWrapper) scheduleJob(
	metadata *cron.JobMetadata,
	wrappedHandler func(context.Context, *config.Config, *pgxpool.Pool),
) error {
	task := gocron.NewTask(func() {
		wrappedHandler(sw.ctx, sw.cfg, sw.pool.Unwrap())
	})

	jobSchedule := sw.buildJobSchedule(metadata)
	if jobSchedule == nil {
		return nil
	}

	options := sw.buildJobOptions(metadata)

	job, err := sw.scheduler.NewJob(jobSchedule, task, options...)
	if err != nil {
		return fmt.Errorf("failed to schedule job: %w", err)
	}

	scheduleInfo := "one-time"
	if metadata.Schedule != nil {
		scheduleInfo = metadata.Schedule.WithJitter
	}
	logger.Info(sw.ctx, "Job scheduled successfully",
		logger.WithString("job", metadata.Name),
		logger.WithString("job_id", job.ID().String()),
		logger.WithString("schedule", scheduleInfo))

	return nil
}

func (sw *SchedulerWrapper) buildJobSchedule(metadata *cron.JobMetadata) gocron.JobDefinition {
	switch jobConfig := metadata.Config.(type) {
	case config.ConfigCronJobsResyncContracts:
		if jobConfig.RunAtStartup {
			return gocron.OneTimeJob(gocron.OneTimeJobStartImmediately())
		}
		logger.Warn(sw.ctx, "Job has no schedule or startup flag, skipping",
			logger.WithString("job", metadata.Name))
		return nil

	case config.ConfigCronJobsTelegramBot:
		if jobConfig.RunAtStartup {
			return gocron.OneTimeJob(gocron.OneTimeJobStartImmediately())
		}
		logger.Warn(sw.ctx, "Telegram bot is disabled",
			logger.WithString("job", metadata.Name))
		return nil

	default:
		if metadata.Schedule == nil {
			logger.Warn(sw.ctx, "Job has no schedule, skipping",
				logger.WithString("job", metadata.Name))
			return nil
		}

		scheduleExpr := metadata.Schedule.WithJitter
		if scheduleExpr == "" {
			scheduleExpr = metadata.Schedule.Original
		}
		scheduleExpr = convertTo5FieldCron(scheduleExpr)
		return gocron.CronJob(scheduleExpr, false)
	}
}

func (sw *SchedulerWrapper) buildJobOptions(metadata *cron.JobMetadata) []gocron.JobOption {
	options := []gocron.JobOption{
		gocron.WithName(metadata.Name),
		gocron.WithSingletonMode(gocron.LimitModeWait),
		gocron.WithEventListeners(
			gocron.BeforeJobRuns(func(jobID uuid.UUID, jobName string) {
				logger.Info(sw.ctx, "Job started",
					logger.WithString("job_id", jobID.String()),
					logger.WithString("job", jobName))
			}),
			gocron.AfterJobRuns(func(jobID uuid.UUID, jobName string) {
				logger.Info(sw.ctx, "Job completed",
					logger.WithString("job_id", jobID.String()),
					logger.WithString("job", jobName))
			}),
		),
	}

	if metadata.RunAtStartup {
		options = append(options, gocron.WithStartAt(gocron.WithStartImmediately()))
	}

	return options
}

// Start starts the scheduler.
func (sw *SchedulerWrapper) Start() {
	sw.scheduler.Start()
	logger.Info(sw.ctx, "Scheduler started with enhanced telemetry and concurrency control")
}

// Shutdown stops the scheduler.
func (sw *SchedulerWrapper) Shutdown() error {
	return sw.scheduler.Shutdown()
}

func parseTimezone(ctx context.Context, timezone string) *time.Location {
	if timezone == "" {
		timezone = "UTC"
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		logger.Fatalf(ctx, "Invalid timezone %s: %v", timezone, err)
	}
	return loc
}

func convertTo5FieldCron(cronExpr string) string {
	fields := strings.Fields(cronExpr)
	if len(fields) == cronFieldCount6 {
		return strings.Join(fields[1:], " ")
	}
	return cronExpr
}
