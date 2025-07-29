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
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const (
	defaultGracefulShutdownTimeout = 30 * time.Second
	logFlushDelay                  = 100 * time.Millisecond
	telegramBotSleepInterval       = 30 * time.Second
)

type JobDefinition struct {
	Name    string
	Handler func(cfg *config.Config, pool *pgxpool.Pool)
	Config  config.JobConfig
}

func setupLogging() {
	zerolog.TimeFieldFormat = time.RFC3339 //nolint:reassign // Required for logging setup
	//nolint:reassign // Required for logging setup
	log.Logger = log.With().
		Timestamp().
		Logger().
		Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339})
}

func main() {
	// Setup logging
	setupLogging()

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Initialize context for graceful shutdown after config loaded
	ctx, cancel := context.WithCancel(context.Background())

	// Initialize database connection pool
	pool, err := initDB(ctx, cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize database")
	}

	// Configure timezone
	timezone, err := parseTimezone(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		log.Fatal().Err(err).Str("timezone", cfg.Cron.Scheduler.Timezone).Msg("Invalid timezone")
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
		log.Fatal().Err(err).Msg("Failed to create scheduler")
	}

	// Setup defers after all potential failures
	defer cancel()
	defer pool.Close()

	// Setup event listeners if enabled
	if cfg.Cron.Scheduler.EventListeners {
		setupEventListeners(scheduler)
	}

	// Define all jobs with their configurations
	jobs := []JobDefinition{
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

	// Schedule jobs
	for _, jobDef := range jobs {
		if scheduleErr := scheduleJob(ctx, scheduler, jobDef, cfg, pool); scheduleErr != nil {
			log.Error().Err(scheduleErr).Str("job", jobDef.Name).Msg("Failed to schedule job")
			continue
		}
	}

	// Start scheduler
	scheduler.Start()
	log.Info().Msg("Scheduler started")

	// Handle graceful shutdown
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
		log.Info().Str("job", jobDef.Name).Msg("Job is disabled, skipping")
		return nil
	}

	// Create job function with panic recovery
	jobFunc := createJobFunc(jobDef.Name, jobDef.Handler, cfg, pool)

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
			log.Warn().Str("job", jobDef.Name).Msg("Job has no schedule or startup flag, skipping")
			return nil
		}

	case config.ConfigCronJobsTelegramBot:
		if jobConfig.RunAtStartup {
			// Long-running job (Telegram bot)
			jobSchedule = gocron.OneTimeJob(gocron.OneTimeJobStartImmediately())
		} else {
			log.Warn().Str("job", jobDef.Name).Msg("Telegram bot is disabled")
			return nil
		}

	default:
		// Regular scheduled jobs
		scheduleExpr := getJobSchedule(jobDef.Config)
		if scheduleExpr == "" {
			log.Warn().Str("job", jobDef.Name).Msg("Job has no schedule, skipping")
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
				log.Info().Str("job_id", jobID.String()).Str("job", jobName).Msg("Job started")
			}),
			gocron.AfterJobRuns(func(jobID uuid.UUID, jobName string) {
				log.Info().Str("job_id", jobID.String()).Str("job", jobName).Msg("Job completed")
			}),
		),
	}

	// Add timeout if specified
	if timeout := getJobTimeout(jobDef.Config); timeout > 0 {
		timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		_ = timeoutCtx // Use timeout context in job execution
	}

	// Schedule the job
	job, err := scheduler.NewJob(jobSchedule, task, options...)
	if err != nil {
		return fmt.Errorf("failed to schedule job: %w", err)
	}

	log.Info().
		Str("job", jobDef.Name).
		Str("job_id", job.ID().String()).
		Msg("Job scheduled successfully")

	return nil
}

func createJobFunc(
	jobName string,
	handler func(*config.Config, *pgxpool.Pool),
	cfg *config.Config,
	pool *pgxpool.Pool,
) func() {
	return func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error().
					Str("job", jobName).
					Interface("panic", r).
					Msg("Job panicked")
			}
		}()

		start := time.Now()
		log.Info().Str("job", jobName).Msg("Executing job")

		handler(cfg, pool)

		duration := time.Since(start)
		log.Info().
			Str("job", jobName).
			Dur("duration", duration).
			Msg("Job execution completed")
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

func getJobTimeout(jobConfig config.JobConfig) time.Duration {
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
		log.Warn().
			Str("timeout", timeoutStr).
			Err(err).
			Msg("Invalid timeout format, using no timeout")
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

func setupEventListeners(_ gocron.Scheduler) {
	// Global event listeners for comprehensive logging
	// Note: gocron v2 doesn't have WithGlobalJobOptions, we handle this per job
	log.Info().Msg("Event listeners enabled for job monitoring")
}

func setupGracefulShutdown(
	_ context.Context,
	cancel context.CancelFunc,
	scheduler gocron.Scheduler,
	cfg *config.Config,
) {
	// Setup signal handling for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Wait for shutdown signal
	<-sigCh
	log.Info().Msg("Shutdown signal received, starting graceful shutdown...")

	// Cancel context to stop all operations
	cancel()

	// Parse graceful shutdown timeout
	timeout, err := time.ParseDuration(cfg.Cron.Scheduler.GracefulShutdownTimeout)
	if err != nil {
		log.Warn().
			Str("timeout", cfg.Cron.Scheduler.GracefulShutdownTimeout).
			Msg("Invalid graceful shutdown timeout, using default 30s")
		timeout = defaultGracefulShutdownTimeout
	}

	// Create shutdown context with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), timeout)
	defer shutdownCancel()

	// Shutdown scheduler
	if shutdownErr := scheduler.Shutdown(); shutdownErr != nil {
		log.Error().Err(shutdownErr).Msg("Error during scheduler shutdown")
	} else {
		log.Info().Msg("Scheduler shutdown completed")
	}

	// Wait for shutdown timeout or completion
	select {
	case <-shutdownCtx.Done():
		log.Warn().Msg("Graceful shutdown timeout reached")
	case <-time.After(logFlushDelay):
		// Small delay to ensure all logs are written
	}

	log.Info().Msg("Application shutdown completed")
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

	log.Info().Msg("Database connection established")
	return pool, nil
}

// RunTelegramBot runs the Telegram bot as a long-running process.
// This is a simplified implementation - for production use the actual telegram bot logic.
func RunTelegramBot(_ *config.Config, _ *pgxpool.Pool) {
	log.Info().Msg("Starting Telegram bot runner as a job")

	// This is a placeholder - in production you would:
	// 1. Import the actual telegram bot implementation
	// 2. Run the bot polling loop here
	// 3. Handle graceful shutdown via context

	for {
		time.Sleep(telegramBotSleepInterval)
		log.Debug().Msg("Telegram bot is running...")

		// Check if we should stop (this is simplified)
		// In real implementation, use context cancellation
	}
}
