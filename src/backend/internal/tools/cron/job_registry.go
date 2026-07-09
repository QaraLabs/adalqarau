package cron

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// JobHandler represents a job function signature.
type JobHandler func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool)

// JobMetadata contains metadata about a registered job.
type JobMetadata struct {
	ID           string
	Name         string
	Handler      JobHandler
	Config       config.JobConfig
	Schedule     *ValidatedSchedule
	Timeout      time.Duration
	Enabled      bool
	RegisteredAt time.Time
}

// JobRegistry manages job registration and metadata.
type JobRegistry struct {
	mu        sync.RWMutex
	jobs      map[string]*JobMetadata // key: job name
	validator *ScheduleValidator
}

// NewJobRegistry creates a new job registry.
func NewJobRegistry() *JobRegistry {
	return &JobRegistry{
		jobs:      make(map[string]*JobMetadata),
		validator: NewScheduleValidator(),
	}
}

// RegisterJob registers a job with validation and unique ID generation.
func (jr *JobRegistry) RegisterJob(
	ctx context.Context,
	name string,
	handler JobHandler,
	cfg config.JobConfig,
) (*JobMetadata, error) {
	const op = "cron.JobRegistry.RegisterJob"

	if name == "" {
		return nil, fmt.Errorf("%s: %w", op, errors.New("job name cannot be empty"))
	}
	if handler == nil {
		return nil, fmt.Errorf("%s: %w", op, errors.New("job handler cannot be nil"))
	}
	if cfg == nil {
		return nil, fmt.Errorf("%s: %w", op, errors.New("job config cannot be nil"))
	}

	jr.mu.Lock()
	defer jr.mu.Unlock()

	// Check if job already exists
	if _, exists := jr.jobs[name]; exists {
		return nil, fmt.Errorf("%s: job with name '%s' already registered", op, name)
	}

	// Generate unique ID
	jobID := uuid.New().String()

	// Parse timeout
	timeout := jr.parseTimeout(ctx, cfg)

	// Validate schedule if it's a scheduled job
	var validatedSchedule *ValidatedSchedule
	scheduleStr := jr.getJobSchedule(cfg)
	if scheduleStr != "" {
		var err error
		validatedSchedule, err = jr.validator.ValidateSchedule(scheduleStr)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid schedule for job '%s': %w", op, name, err)
		}

		logger.Info(ctx, "Job schedule validated",
			slog.String("operation", op),
			slog.String("job", name),
			slog.String("original_schedule", validatedSchedule.Original),
			slog.String("jittered_schedule", validatedSchedule.WithJitter),
			slog.String("jitter_range", validatedSchedule.JitterRange.String()))
	}

	// Create job metadata
	metadata := &JobMetadata{
		ID:           jobID,
		Name:         name,
		Handler:      handler,
		Config:       cfg,
		Schedule:     validatedSchedule,
		Timeout:      timeout,
		Enabled:      cfg.IsEnabled(),
		RegisteredAt: time.Now(),
	}

	// Store in registry
	jr.jobs[name] = metadata

	logger.Info(ctx, "Job registered successfully",
		slog.String("operation", op),
		slog.String("job", name),
		slog.String("job_id", jobID),
		slog.Bool("enabled", metadata.Enabled),
		slog.String("timeout", timeout.String()))

	return metadata, nil
}

// GetJob retrieves a job by name.
func (jr *JobRegistry) GetJob(name string) (*JobMetadata, bool) {
	jr.mu.RLock()
	defer jr.mu.RUnlock()
	job, exists := jr.jobs[name]
	return job, exists
}

// GetAllJobs returns all registered jobs.
func (jr *JobRegistry) GetAllJobs() map[string]*JobMetadata {
	jr.mu.RLock()
	defer jr.mu.RUnlock()

	result := make(map[string]*JobMetadata)
	for name, job := range jr.jobs {
		result[name] = job
	}
	return result
}

// GetEnabledJobs returns only enabled jobs.
func (jr *JobRegistry) GetEnabledJobs() map[string]*JobMetadata {
	jr.mu.RLock()
	defer jr.mu.RUnlock()

	result := make(map[string]*JobMetadata)
	for name, job := range jr.jobs {
		if job.Enabled {
			result[name] = job
		}
	}
	return result
}

// UnregisterJob removes a job from the registry.
func (jr *JobRegistry) UnregisterJob(ctx context.Context, name string) error {
	const op = "cron.JobRegistry.UnregisterJob"

	jr.mu.Lock()
	defer jr.mu.Unlock()

	if _, exists := jr.jobs[name]; !exists {
		return fmt.Errorf("%s: job '%s' not found", op, name)
	}

	delete(jr.jobs, name)

	logger.Info(ctx, "Job unregistered",
		slog.String("operation", op),
		slog.String("job", name))

	return nil
}

// ValidateAllSchedules validates all registered job schedules.
func (jr *JobRegistry) ValidateAllSchedules() error {
	const op = "cron.JobRegistry.ValidateAllSchedules"

	jr.mu.RLock()
	defer jr.mu.RUnlock()

	var errorMessages []string
	for name, job := range jr.jobs {
		if job.Schedule != nil {
			// Re-validate schedule
			_, err := jr.validator.ValidateSchedule(job.Schedule.Original)
			if err != nil {
				errorMessages = append(errorMessages, fmt.Sprintf("job '%s': %v", name, err))
			}
		}
	}

	if len(errorMessages) > 0 {
		return fmt.Errorf("%s: schedule validation errorMessages: %v", op, errorMessages)
	}

	return nil
}

// getJobSchedule extracts schedule from job config.
func (jr *JobRegistry) getJobSchedule(jobConfig config.JobConfig) string {
	switch c := jobConfig.(type) {
	case config.ConfigCronJobsCleanupExpiredCache:
		return c.Schedule
	case config.ConfigCronJobsCollectEnstruPrices:
		return c.Schedule
	case config.ConfigCronJobsProcessAnomalousPrices:
		return c.Schedule
	case config.ConfigCronJobsProcessContractDiff:
		return c.Schedule
	case config.ConfigCronJobsProcessContractFragmentation:
		return c.Schedule
	case config.ConfigCronJobsProcessDumpingContracts:
		return c.Schedule
	case config.ConfigCronJobsProcessFrequentCobiddersPairs:
		return c.Schedule
	case config.ConfigCronJobsProcessFrequentCobiddersTriples:
		return c.Schedule
	case config.ConfigCronJobsProcessMinimalDumpingContracts:
		return c.Schedule
	case config.ConfigCronJobsProcessPairs:
		return c.Schedule
	case config.ConfigCronJobsProcessProblematicContracts:
		return c.Schedule
	case config.ConfigCronJobsProcessRiskIndicators:
		return c.Schedule
	case config.ConfigCronJobsProcessUnloadRequests:
		return c.Schedule
	case config.ConfigCronJobsProcessAnalytics:
		return c.Schedule
	case config.ConfigCronJobsProcessSuspiciousContracts:
		return c.Schedule
	default:
		return ""
	}
}

// parseTimeout extracts timeout from job config.
func (jr *JobRegistry) parseTimeout(ctx context.Context, jobConfig config.JobConfig) time.Duration {
	var timeoutStr string

	switch c := jobConfig.(type) {
	case config.ConfigCronJobsCleanupExpiredCache:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsCollectEnstruPrices:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessAnomalousPrices:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessContractDiff:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessContractFragmentation:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessDumpingContracts:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessFrequentCobiddersPairs:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessFrequentCobiddersTriples:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessMinimalDumpingContracts:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessPairs:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessProblematicContracts:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessRiskIndicators:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessUnloadRequests:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessAnalytics:
		timeoutStr = c.Timeout
	case config.ConfigCronJobsProcessSuspiciousContracts:
		timeoutStr = c.Timeout
	default:
		return 0
	}

	if timeoutStr == "" {
		return 0
	}

	timeout, err := time.ParseDuration(timeoutStr)
	if err != nil {
		logger.Warn(ctx, "Invalid timeout format, using no timeout",
			slog.String("timeout", timeoutStr),
			logger.WithError(err))
		return 0
	}

	return timeout
}

// GetJobsCount returns the total number of registered jobs.
func (jr *JobRegistry) GetJobsCount() int {
	jr.mu.RLock()
	defer jr.mu.RUnlock()
	return len(jr.jobs)
}

// GetEnabledJobsCount returns the number of enabled jobs.
func (jr *JobRegistry) GetEnabledJobsCount() int {
	jr.mu.RLock()
	defer jr.mu.RUnlock()

	count := 0
	for _, job := range jr.jobs {
		if job.Enabled {
			count++
		}
	}
	return count
}
