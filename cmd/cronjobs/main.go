package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/DACA-Project/daca-api/internal/adapter/telegram"
	"github.com/DACA-Project/daca-api/internal/tools/cron"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/job_failure"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/cmd/cronjobs/cache_warmup"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/collect_enstru_prices"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/fill_enstru_price_gaps"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/gap_fill_contracts_1"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/gap_fill_contracts_2"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/gap_fill_contracts_3"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/gap_fill_contracts_4"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/gap_fill_contracts_5"
	process_problematic_contracts "github.com/DACA-Project/daca-api/cmd/cronjobs/process_accelerated_payments"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_anomalous_prices"
	process_contract_fragmentation "github.com/DACA-Project/daca-api/cmd/cronjobs/process_contract_fragmentation"
	process_contract_diff "github.com/DACA-Project/daca-api/cmd/cronjobs/process_contract_sum_increase"
	process_frequent_cobidders "github.com/DACA-Project/daca-api/cmd/cronjobs/process_joint_bidders"
	process_minimal_dumping_contracts "github.com/DACA-Project/daca-api/cmd/cronjobs/process_minimal_dumping"
	process_pairs "github.com/DACA-Project/daca-api/cmd/cronjobs/process_partnership_intensity"
	process_dumping_contracts "github.com/DACA-Project/daca-api/cmd/cronjobs/process_super_dumping"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_unload_requests"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/refresh_analytics_cache"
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

	// MaxConnectionLifetime defines the maximum lifetime for database connections.
	MaxConnectionLifetime = 30 * time.Minute
	// MaxConnectionIdleTime defines the maximum idle time for database connections.
	MaxConnectionIdleTime = 5 * time.Minute
	// DatabaseConnectTimeout defines the timeout for database connection attempts.
	DatabaseConnectTimeout = 10 * time.Second

	// Job failure tracking configuration.
	jobFailureSummaryInterval = 2 * time.Hour
	jobFailureMaxCount        = 5

	// cronFieldCount6 represents the number of fields in a 6-field cron expression (with seconds).
	cronFieldCount6 = 6
)

type JobDefinition struct {
	Name    string
	Handler func(ctx context.Context, cfg *config.Config, pool *database.Pool)
	Config  config.JobConfig
}

// convertTo5FieldCron converts a 6-field cron expression to 5-field format by removing seconds.
func convertTo5FieldCron(cronExpr string) string {
	fields := strings.Fields(cronExpr)
	if len(fields) == cronFieldCount6 {
		// Remove the first field (seconds) and return the remaining 5 fields
		return strings.Join(fields[1:], " ")
	}
	return cronExpr
}

func main() {
	// Initialize application components
	ctx, cancel, cfg, pool, scheduler := initializeApp()
	defer cancel()
	defer pool.Close()

	// Initialize job registry
	jobRegistry := cron.NewJobRegistry()

	// Initialize telemetry manager
	telemetryManager := cron.NewJobTelemetryManager(pool.Unwrap())
	telemetryManager.StartCleanupJob(ctx, 30*24*time.Hour) // 30 days retention

	// Initialize failure tracker with persistent storage
	failureTracker := initializeFailureTracker(ctx, cfg, pool)

	// Initialize advisory lock manager for distributed singleton enforcement
	lockManager := cron.NewAdvisoryLockManager(pool.Unwrap())

	// Initialize job wrapper with concurrency limits and distributed locking
	jobWrapper := cron.NewJobWrapperWithLockManager(
		cfg.Cron.Scheduler.MaxConcurrentJobs,
		failureTracker,
		lockManager,
	)

	// Start periodic summary for failure tracking
	if failureTracker != nil {
		failureTracker.StartPeriodicSummary(ctx)
	}

	// Setup event listeners if enabled
	if cfg.Cron.Scheduler.EventListeners {
		setupEventListeners(ctx, scheduler)
	}

	// Register and schedule all jobs
	registerAndScheduleJobs(ctx, scheduler, jobRegistry, jobWrapper, telemetryManager, cfg, pool)

	// Start scheduler and handle graceful shutdown
	scheduler.Start()
	logger.Info(ctx, "Scheduler started with enhanced telemetry and concurrency control")
	setupGracefulShutdown(ctx, cancel, scheduler, cfg)
}

func initializeFailureTracker(
	ctx context.Context,
	cfg *config.Config,
	pool *database.Pool,
) *job_failure.FailureTracker {
	// Initialize Telegram adapter if configured
	var telegramAdapter *telegram.Adapter
	if cfg.Telegram.ChatId != "" {
		// Parse chat ID from string to int64
		chatID, err := strconv.ParseInt(cfg.Telegram.ChatId, 10, 64)
		if err != nil {
			logger.Error(ctx, "Invalid Telegram chat ID format",
				logger.WithString("chat_id", cfg.Telegram.ChatId),
				logger.WithError(err))
		} else {
			telegramAdapter = telegram.New(cfg.Telegram.Token, chatID)
			logger.Info(ctx, "Telegram adapter initialized for job failure notifications")
		}
	} else {
		logger.Warn(ctx, "Telegram admin chat ID not configured, job failure notifications will only be logged")
	}

	// Configure failure tracker with persistent storage
	trackerCfg := &job_failure.Config{
		TelegramAdapter: telegramAdapter,
		SummaryInterval: jobFailureSummaryInterval, // Send summary every 2 hours
		MaxFailureCount: jobFailureMaxCount,        // Dead-letter after 5 failures
		Pool:            pool.Unwrap(),             // Enable persistence
	}

	tracker := job_failure.NewFailureTracker(trackerCfg)

	// Load existing failure state from database
	if err := tracker.LoadStateFromDB(ctx); err != nil {
		logger.Error(ctx, "Failed to load job failure state from database",
			logger.WithError(err))
	}

	logger.Info(ctx, "Job failure tracker initialized with persistence",
		logger.WithString("summary_interval", trackerCfg.SummaryInterval.String()),
		logger.WithInt("max_failure_count", trackerCfg.MaxFailureCount))

	return tracker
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

func initializeApp() (context.Context, context.CancelFunc, *config.Config, *database.Pool, gocron.Scheduler) {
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
	jobs := append(defineCoreJobs(cfg), defineSupportJobs(cfg)...)
	return jobs
}

func defineCoreJobs(cfg *config.Config) []JobDefinition {
	return []JobDefinition{
		{
			Name: "sync_contracts",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				sync_contracts.RunSyncContractsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.SyncContracts,
		},
		{
			Name: "resync_contracts",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				resync_contracts.RunResyncContractsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.ResyncContracts,
		},
		{
			Name: "process_contract_diff",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				process_contract_diff.RunContractDiffCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.ProcessContractDiff,
		},
		{
			Name: "process_contract_fragmentation",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				process_contract_fragmentation.RunContractFragmentationCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.ProcessContractFragmentation,
		},
		{
			Name: "process_pairs",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				process_pairs.RunProcessPairsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.ProcessPairs,
		},
		{
			Name: "process_problematic_contracts",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				process_problematic_contracts.RunProblematicContractsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.ProcessProblematicContracts,
		},
		{
			Name: "process_dumping_contracts",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				process_dumping_contracts.RunProcessDumpingContractsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.ProcessDumpingContracts,
		},
		{
			Name: "process_minimal_dumping_contracts",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				process_minimal_dumping_contracts.RunProcessMinimalDumpingContractsCron(
					ctx,
					cfg,
					pool,
				)
			},
			Config: cfg.Cron.Jobs.ProcessMinimalDumpingContracts,
		},
		{
			Name: "gap_fill_contracts_1",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				gap_fill_contracts_1.RunGapFillContractsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.GapFillContracts1,
		},
		{
			Name: "gap_fill_contracts_2",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				gap_fill_contracts_2.RunGapFillContractsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.GapFillContracts2,
		},
		{
			Name: "gap_fill_contracts_3",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				gap_fill_contracts_3.RunGapFillContractsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.GapFillContracts3,
		},
		{
			Name: "gap_fill_contracts_4",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				gap_fill_contracts_4.RunGapFillContractsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.GapFillContracts4,
		},
		{
			Name: "gap_fill_contracts_5",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				gap_fill_contracts_5.RunGapFillContractsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.GapFillContracts5,
		},
	}
}

func defineSupportJobs(cfg *config.Config) []JobDefinition {
	return []JobDefinition{
		{
			Name: "process_frequent_cobidders",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				process_frequent_cobidders.RunProcessFrequentCobiddersCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.ProcessFrequentCobidders,
		},
		{
			Name: "collect_enstru_prices",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				collect_enstru_prices.RunCollectEnstruPricesCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.CollectEnstruPrices,
		},
		{
			Name: "fill_enstru_price_gaps",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				fill_enstru_price_gaps.RunFillEnstruPriceGapsCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.FillEnstruPriceGaps,
		},
		{
			Name: "process_anomalous_prices",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				process_anomalous_prices.RunProcessAnomalousPricesCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.ProcessAnomalousPrices,
		},
		{
			Name: "process_unload_requests",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				process_unload_requests.RunProcessUnloadRequests(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.ProcessUnloadRequests,
		},
		{
			Name: "refresh_analytics_cache",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				refresh_analytics_cache.RunRefreshAnalyticsCacheCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.RefreshAnalyticsCache,
		},
		{
			Name: "cache_warmup",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				cache_warmup.RunCacheWarmupCron(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.CacheWarmup,
		},
		{
			Name: "telegram_bot",
			Handler: func(ctx context.Context, cfg *config.Config, pool *database.Pool) {
				RunTelegramBot(ctx, cfg, pool)
			},
			Config: cfg.Cron.Jobs.TelegramBot,
		},
	}
}

func registerAndScheduleJobs(
	ctx context.Context,
	scheduler gocron.Scheduler,
	jobRegistry *cron.JobRegistry,
	jobWrapper *cron.JobWrapper,
	telemetryManager *cron.JobTelemetryManager,
	cfg *config.Config,
	pool *database.Pool,
) {
	// Define all jobs
	jobDefinitions := defineJobs(cfg)

	for _, jobDef := range jobDefinitions {
		// Create adapter function to convert database.Pool to pgxpool.Pool for legacy cron system
		adapterHandler := func(ctx context.Context, cfg *config.Config, pgxPool *pgxpool.Pool) {
			jobDef.Handler(ctx, cfg, database.NewPool(pgxPool))
		}

		// Register job in registry
		metadata, err := jobRegistry.RegisterJob(ctx, jobDef.Name, adapterHandler, jobDef.Config)
		if err != nil {
			logger.Error(ctx, "Failed to register job",
				logger.WithString("job", jobDef.Name),
				logger.WithError(err))
			continue
		}

		if !metadata.Enabled {
			logger.Info(ctx, "Job is disabled, skipping scheduling",
				logger.WithString("job", jobDef.Name))
			continue
		}

		// Create wrapped handler with telemetry
		wrappedHandler := createTelemetryWrappedHandler(
			metadata.Name,
			metadata.Handler,
			telemetryManager,
			jobWrapper,
			metadata.Config,
			metadata.Timeout,
		)

		// Schedule the job
		if err = scheduleJobWithRegistry(ctx, scheduler, metadata, wrappedHandler, cfg, pool); err != nil {
			logger.Error(ctx, "Failed to schedule job",
				logger.WithString("job", metadata.Name),
				logger.WithError(err))
			continue
		}
	}

	// Validate all schedules
	if err := jobRegistry.ValidateAllSchedules(); err != nil {
		logger.Error(ctx, "Schedule validation failed", logger.WithError(err))
	}

	logger.Info(ctx, "Job registration and scheduling completed",
		logger.WithInt("total_jobs", jobRegistry.GetJobsCount()),
		logger.WithInt("enabled_jobs", jobRegistry.GetEnabledJobsCount()))
}

func createTelemetryWrappedHandler(
	jobName string,
	handler cron.JobHandler,
	telemetryManager *cron.JobTelemetryManager,
	jobWrapper *cron.JobWrapper,
	jobConfig config.JobConfig,
	timeout time.Duration,
) func(context.Context, *config.Config, *pgxpool.Pool) {
	// First wrap with job wrapper (handles timeout and concurrency)
	wrappedHandler := jobWrapper.WrapJobWithLimits(jobName, handler, jobConfig, timeout)

	// Then wrap with telemetry
	return func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {
		// Start telemetry tracking
		record, err := telemetryManager.StartJobExecution(
			ctx,
			jobName,
			uuid.New().String(),
			map[string]interface{}{
				"timeout": timeout.String(),
				"config":  jobConfig,
			},
		)
		if err != nil {
			logger.Error(ctx, "Failed to start job telemetry tracking",
				logger.WithString("job", jobName),
				logger.WithError(err))
			// Continue execution even if telemetry fails
		}

		start := time.Now()
		var jobErr error
		status := cron.JobStatusCompleted

		// Execute the wrapped handler
		func() {
			defer func() {
				if r := recover(); r != nil {
					jobErr = fmt.Errorf("job panicked: %v", r)
					status = cron.JobStatusFailed
					panic(r) // Re-panic to let the job wrapper handle it
				}
			}()

			wrappedHandler(ctx, cfg, pool)
		}()

		// Complete telemetry tracking
		if record != nil {
			duration := time.Since(start)
			if err = telemetryManager.CompleteJobExecution(ctx, record.ID, status, &duration, jobErr); err != nil {
				logger.Error(ctx, "Failed to complete job telemetry tracking",
					logger.WithString("job", jobName),
					logger.WithError(err))
			}
		}
	}
}

func scheduleJobWithRegistry(
	ctx context.Context,
	scheduler gocron.Scheduler,
	metadata *cron.JobMetadata,
	wrappedHandler func(context.Context, *config.Config, *pgxpool.Pool),
	cfg *config.Config,
	pool *database.Pool,
) error {
	// Create task with closure that captures the required parameters
	task := gocron.NewTask(func() {
		wrappedHandler(ctx, cfg, pool.Unwrap())
	})

	// Build job schedule based on job type
	var jobSchedule gocron.JobDefinition

	// Handle different job types
	switch jobConfig := metadata.Config.(type) {
	case config.ConfigCronJobsResyncContracts:
		if jobConfig.RunAtStartup {
			jobSchedule = gocron.OneTimeJob(gocron.OneTimeJobStartImmediately())
		} else {
			logger.Warn(ctx, "Job has no schedule or startup flag, skipping",
				logger.WithString("job", metadata.Name))
			return nil
		}

	case config.ConfigCronJobsTelegramBot:
		if jobConfig.RunAtStartup {
			jobSchedule = gocron.OneTimeJob(gocron.OneTimeJobStartImmediately())
		} else {
			logger.Warn(ctx, "Telegram bot is disabled",
				logger.WithString("job", metadata.Name))
			return nil
		}

	default:
		// Regular scheduled jobs
		if metadata.Schedule == nil {
			logger.Warn(ctx, "Job has no schedule, skipping",
				logger.WithString("job", metadata.Name))
			return nil
		}

		// Use jittered schedule if available, but convert to 5-field format for gocron
		scheduleExpr := metadata.Schedule.WithJitter
		if scheduleExpr == "" {
			scheduleExpr = metadata.Schedule.Original
		}

		// Convert 6-field cron expression (with seconds) to 5-field format for gocron
		scheduleExpr = convertTo5FieldCron(scheduleExpr)
		jobSchedule = gocron.CronJob(scheduleExpr, false)
	}

	// Apply common job options
	options := []gocron.JobOption{
		gocron.WithName(metadata.Name),
		gocron.WithSingletonMode(gocron.LimitModeWait),
		gocron.WithEventListeners(
			gocron.BeforeJobRuns(func(jobID uuid.UUID, jobName string) {
				logger.Info(ctx, "Job started",
					logger.WithString("job_id", jobID.String()),
					logger.WithString("job", jobName))
			}),
			gocron.AfterJobRuns(func(jobID uuid.UUID, jobName string) {
				logger.Info(ctx, "Job completed",
					logger.WithString("job_id", jobID.String()),
					logger.WithString("job", jobName))
			}),
		),
	}

	// Add run at startup option if configured
	if metadata.RunAtStartup {
		options = append(options, gocron.WithStartAt(gocron.WithStartImmediately()))
	}

	// Schedule the job
	job, err := scheduler.NewJob(jobSchedule, task, options...)
	if err != nil {
		return fmt.Errorf("failed to schedule job: %w", err)
	}

	scheduleInfo := "one-time"
	if metadata.Schedule != nil {
		scheduleInfo = metadata.Schedule.WithJitter
	}
	logger.Info(ctx, "Job scheduled successfully",
		logger.WithString("job", metadata.Name),
		logger.WithString("job_id", job.ID().String()),
		logger.WithString("schedule", scheduleInfo))

	return nil
}

func initDB(ctx context.Context, cfg *config.Config) (*database.Pool, error) {
	hostPort := net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DbName)

	// Parse the DSN and configure timeouts
	parseConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database parseConfig: %w", err)
	}

	// Configure connection pool timeouts
	parseConfig.MaxConnLifetime = MaxConnectionLifetime
	parseConfig.MaxConnIdleTime = MaxConnectionIdleTime
	parseConfig.HealthCheckPeriod = 1 * time.Minute
	parseConfig.ConnConfig.ConnectTimeout = DatabaseConnectTimeout

	pool, err := pgxpool.NewWithConfig(ctx, parseConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Test connection
	if pingErr := pool.Ping(ctx); pingErr != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", pingErr)
	}

	logger.Info(ctx, "Database connection established")
	return database.NewPool(pool), nil
}

// RunTelegramBot runs the Telegram bot as a long-running process.
// This is a simplified implementation - for production use the actual telegram bot logic.
func RunTelegramBot(ctx context.Context, _ *config.Config, _ *database.Pool) {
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
