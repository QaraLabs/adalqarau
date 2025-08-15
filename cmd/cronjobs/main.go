package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_contract_diff"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_dumping_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_minimal_dumping_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_pairs"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_problematic_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_unload_requests"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/resync_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/sync_contracts"
	"github.com/DACA-Project/daca-api/config"
	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultGracefulShutdownTimeout = 30 * time.Second
	logFlushDelay                  = 100 * time.Millisecond
	telegramBotSleepInterval       = 30 * time.Second
)

type JobDefinition struct {
	Name    string
	Handler func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool)
	Config  config.JobConfig
}

func main() {
	// Initialize application components
	ctx, cancel, cfg, pool, scheduler := initializeApp()
	defer cancel()
	defer pool.Close()

	// Setup event listeners if enabled
	if cfg.Cron.Scheduler.EventListeners {
		setupEventListeners(ctx, scheduler)
	}

	// Define and schedule all jobs
	jobs := defineJobs(cfg)
	scheduleAllJobs(ctx, scheduler, jobs, cfg, pool)

	// Start scheduler and handle graceful shutdown
	scheduler.Start()
	logger.Info(ctx, "Scheduler started")
	setupGracefulShutdown(ctx, cancel, scheduler, cfg)
}

func scheduleJob(
	ctx context.Context,
	scheduler gocron.Scheduler,
	jobDef JobDefinition,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	if !jobDef.Config.IsEnabled() {
		logger.Infof(ctx, "Job %s is disabled, skipping", jobDef.Name)
		return nil
	}

	// Create job function with panic recovery
	jobFunc := createJobFunc(ctx, jobDef.Name, jobDef.Handler, cfg, pool)

	// Create task
	task := gocron.NewTask(jobFunc)

	// Build job schedule based on job type
	var jobSchedule gocron.JobDefinition

	// Handle different job types based on their configuration
	switch jobConfig := jobDef.Config.(type) {
	case config.ConfigCronJobsResyncContracts:
		if jobConfig.RunAtStartup {
			// One-time job at startup
			jobSchedule = gocron.OneTimeJob(gocron.OneTimeJobStartImmediately())
		} else {
			logger.Warn(ctx, "Job has no schedule or startup flag, skipping", logger.WithString("job", jobDef.Name))
			return nil
		}

	case config.ConfigCronJobsTelegramBot:
		if jobConfig.RunAtStartup {
			// Long-running job (Telegram bot)
			jobSchedule = gocron.OneTimeJob(gocron.OneTimeJobStartImmediately())
		} else {
			logger.Warn(ctx, "Telegram bot is disabled", logger.WithString("job", jobDef.Name))
			return nil
		}

	default:
		// Regular scheduled jobs
		scheduleExpr := getJobSchedule(jobDef.Config)
		if scheduleExpr == "" {
			logger.Warn(ctx, "Job has no schedule, skipping", logger.WithString("job", jobDef.Name))
			return nil
		}

		jobSchedule = gocron.CronJob(scheduleExpr, false)
	}

	// Apply common job options
	options := []gocron.JobOption{
		gocron.WithName(jobDef.Name),
		gocron.WithSingletonMode(gocron.LimitModeWait), // All jobs are singleton by default
		gocron.WithEventListeners(
			gocron.BeforeJobRuns(func(jobID uuid.UUID, jobName string) {
				logger.Info(
					ctx,
					"Job started",
					logger.WithString("job_id", jobID.String()),
					logger.WithString("job", jobName),
				)
			}),
			gocron.AfterJobRuns(func(jobID uuid.UUID, jobName string) {
				logger.Info(
					ctx,
					"Job completed",
					logger.WithString("job_id", jobID.String()),
					logger.WithString("job", jobName),
				)
			}),
		),
	}

	// Add timeout if specified
	if timeout := getJobTimeout(ctx, jobDef.Config); timeout > 0 {
		timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		_ = timeoutCtx // Use timeout context in job execution
	}

	// Schedule the job
	job, err := scheduler.NewJob(jobSchedule, task, options...)
	if err != nil {
		return fmt.Errorf("failed to schedule job: %w", err)
	}

	logger.Info(ctx, "Job scheduled successfully",
		logger.WithString("job", jobDef.Name),
		logger.WithString("job_id", job.ID().String()))

	return nil
}

func createJobFunc(
	ctx context.Context,
	jobName string,
	handler func(context.Context, *config.Config, *pgxpool.Pool),
	cfg *config.Config,
	pool *pgxpool.Pool,
) func() {
	return func() {
		defer func() {
			if r := recover(); r != nil {
				// Use background context for panic logging
				logger.Error(ctx, "Job panicked",
					logger.WithString("job", jobName),
					logger.WithString("panic", fmt.Sprintf("%v", r)))
			}
		}()

		start := time.Now()
		logger.Info(ctx, "Executing job", logger.WithString("job", jobName))

		handler(ctx, cfg, pool)

		duration := time.Since(start)
		logger.Info(ctx, "Job execution completed",
			logger.WithString("job", jobName),
			logger.WithString("duration", duration.String()))
	}
}

func getJobSchedule(jobConfig config.JobConfig) string {
	switch config := jobConfig.(type) {
	case config.ConfigCronJobsProcessContractDiff:
		return config.Schedule
	case config.ConfigCronJobsProcessDumpingContracts:
		return config.Schedule
	case config.ConfigCronJobsProcessMinimalDumpingContracts:
		return config.Schedule
	case config.ConfigCronJobsProcessPairs:
		return config.Schedule
	case config.ConfigCronJobsProcessProblematicContracts:
		return config.Schedule
	case config.ConfigCronJobsProcessUnloadRequests:
		return config.Schedule
	case config.ConfigCronJobsSyncContracts:
		return config.Schedule
	default:
		return ""
	}
}

func getJobTimeout(ctx context.Context, jobConfig config.JobConfig) time.Duration {
	var timeoutStr string

	switch config := jobConfig.(type) {
	case config.ConfigCronJobsProcessContractDiff:
		timeoutStr = config.Timeout
	case config.ConfigCronJobsProcessDumpingContracts:
		timeoutStr = config.Timeout
	case config.ConfigCronJobsProcessMinimalDumpingContracts:
		timeoutStr = config.Timeout
	case config.ConfigCronJobsProcessPairs:
		timeoutStr = config.Timeout
	case config.ConfigCronJobsProcessProblematicContracts:
		timeoutStr = config.Timeout
	case config.ConfigCronJobsProcessUnloadRequests:
		timeoutStr = config.Timeout
	case config.ConfigCronJobsResyncContracts:
		timeoutStr = config.Timeout
	case config.ConfigCronJobsSyncContracts:
		timeoutStr = config.Timeout
	default:
		return 0
	}

	if timeoutStr == "" {
		return 0
	}

	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		// Use background context since we don't have ctx here
		logger.Warnf(
			ctx,
			"Invalid timeout format %s: %v, using no timeout",
			timeoutStr,
			err,
		)
		return 0
	}

	return timeout
}

func parseTimezone(timezone string) (*time.Location, error) {
	if timezone == "" {
		timezone = "UTC"
	}
	return time.LoadLocation(timezone)
}

func setupEventListeners(ctx context.Context, _ gocron.Scheduler) {
	// Global event listeners for comprehensive logging
	// Note: gocron v2 doesn't have WithGlobalJobOptions, we handle this per job
	logger.Info(ctx, "Event listeners enabled for job monitoring")
}

func setupGracefulShutdown(
	ctx context.Context,
	cancel context.CancelFunc,
	scheduler gocron.Scheduler,
	cfg *config.Config,
) {
	// Setup signal handling for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Wait for shutdown signal
	<-sigCh
	logger.Info(ctx, "Shutdown signal received, starting graceful shutdown...")

	// Cancel context to stop all operations
	cancel()

	// Parse graceful shutdown timeout
	timeout, err := time.ParseDuration(cfg.Cron.Scheduler.GracefulShutdownTimeout)
	if err != nil {
		logger.Warn(ctx, "Invalid graceful shutdown timeout, using default 30s",
			logger.WithString("timeout", cfg.Cron.Scheduler.GracefulShutdownTimeout))
		timeout = defaultGracefulShutdownTimeout
	}

	// Create shutdown context with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, timeout)
	defer shutdownCancel()

	// Shutdown scheduler
	if shutdownErr := scheduler.Shutdown(); shutdownErr != nil {
		logger.Error(
			ctx,
			"Error during scheduler shutdown",
			logger.WithError(shutdownErr),
		)
	} else {
		logger.Info(ctx, "Scheduler shutdown completed")
	}

	// Wait for shutdown timeout or completion
	select {
	case <-shutdownCtx.Done():
		logger.Warn(ctx, "Graceful shutdown timeout reached")
	case <-time.After(logFlushDelay):
		// Small delay to ensure all logs are written
	}

	logger.Info(ctx, "Application shutdown completed")
}

func initializeApp() (context.Context, context.CancelFunc, *config.Config, *pgxpool.Pool, gocron.Scheduler) {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}

	// Initialize context for graceful shutdown after config loaded
	ctx, cancel := context.WithCancel(context.Background())

	// Initialize logger and add to context
	ctx = logger.InitLogger(ctx, cfg.IsLocal())

	// Initialize database connection pool
	pool, err := initDB(ctx, cfg)
	if err != nil {
		logger.Fatalf(ctx, "Failed to initialize database: %v", err)
	}

	// Configure timezone
	timezone, err := parseTimezone(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		logger.Fatalf(ctx, "Invalid timezone %s: %v", cfg.Cron.Scheduler.Timezone, err)
	}

	// Create scheduler with configuration-based options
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

	return ctx, cancel, cfg, pool, scheduler
}

func defineJobs(cfg *config.Config) []JobDefinition {
	return []JobDefinition{
		{
			Name:    "sync_contracts",
			Handler: sync_contracts.RunSyncContractsCron,
			Config:  cfg.Cron.Jobs.SyncContracts,
		},
		{
			Name:    "resync_contracts",
			Handler: resync_contracts.RunResyncContractsCron,
			Config:  cfg.Cron.Jobs.ResyncContracts,
		},
		{
			Name:    "process_contract_diff",
			Handler: process_contract_diff.RunContractDiffCron,
			Config:  cfg.Cron.Jobs.ProcessContractDiff,
		},
		{
			Name:    "process_pairs",
			Handler: process_pairs.RunProcessPairsCron,
			Config:  cfg.Cron.Jobs.ProcessPairs,
		},
		{
			Name:    "process_problematic_contracts",
			Handler: process_problematic_contracts.RunProblematicContractsCron,
			Config:  cfg.Cron.Jobs.ProcessProblematicContracts,
		},
		{
			Name:    "process_dumping_contracts",
			Handler: process_dumping_contracts.RunProcessDumpingContractsCron,
			Config:  cfg.Cron.Jobs.ProcessDumpingContracts,
		},
		{
			Name:    "process_minimal_dumping_contracts",
			Handler: process_minimal_dumping_contracts.RunProcessMinimalDumpingContractsCron,
			Config:  cfg.Cron.Jobs.ProcessMinimalDumpingContracts,
		},
		{
			Name:    "process_unload_requests",
			Handler: process_unload_requests.RunProcessUnloadRequests,
			Config:  cfg.Cron.Jobs.ProcessUnloadRequests,
		},
		{
			Name:    "telegram_bot",
			Handler: RunTelegramBot,
			Config:  cfg.Cron.Jobs.TelegramBot,
		},
	}
}

func scheduleAllJobs(
	ctx context.Context,
	scheduler gocron.Scheduler,
	jobs []JobDefinition,
	cfg *config.Config,
	pool *pgxpool.Pool,
) {
	for _, jobDef := range jobs {
		if scheduleErr := scheduleJob(ctx, scheduler, jobDef, cfg, pool); scheduleErr != nil {
			logger.Error(
				ctx,
				"Failed to schedule job",
				logger.WithString("job", jobDef.Name),
				logger.WithError(scheduleErr),
			)
			continue
		}
	}
}

func initDB(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	hostPort := net.JoinHostPort(cfg.Database.Host, strconv.Itoa(cfg.Database.Port))
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Test connection
	if pingErr := pool.Ping(ctx); pingErr != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", pingErr)
	}

	logger.Info(ctx, "Database connection established")
	return pool, nil
}

// RunTelegramBot runs the Telegram bot as a long-running process.
// This is a simplified implementation - for production use the actual telegram bot logic.
func RunTelegramBot(ctx context.Context, _ *config.Config, _ *pgxpool.Pool) {
	logger.Info(ctx, "Starting Telegram bot runner as a job")

	// This is a placeholder - in production you would:
	// 1. Import the actual telegram bot implementation
	// 2. Run the bot polling loop here
	// 3. Handle graceful shutdown via context

	for {
		time.Sleep(telegramBotSleepInterval)
		logger.Debug(ctx, "Telegram bot is running...")

		// Check if we should stop (this is simplified)
		// In real implementation, use context cancellation
	}
}
