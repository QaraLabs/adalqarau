package cron

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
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
	if name == "" {
		return nil, errors.New("job name cannot be empty")
	}
	if handler == nil {
		return nil, errors.New("job handler cannot be nil")
	}
	if cfg == nil {
		return nil, errors.New("job config cannot be nil")
	}

	jr.mu.Lock()
	defer jr.mu.Unlock()

	// Check if job already exists
	if _, exists := jr.jobs[name]; exists {
		return nil, fmt.Errorf("job with name '%s' already registered", name)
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
			return nil, fmt.Errorf("invalid schedule for job '%s': %w", name, err)
		}

		logger.Info(ctx, "Job schedule validated",
			logger.WithString("job", name),
			logger.WithString("original_schedule", validatedSchedule.Original),
			logger.WithString("jittered_schedule", validatedSchedule.WithJitter),
			logger.WithString("jitter_range", validatedSchedule.JitterRange.String()))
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
		logger.WithString("job", name),
		logger.WithString("job_id", jobID),
		logger.WithBool("enabled", metadata.Enabled),
		logger.WithString("timeout", timeout.String()))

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
	jr.mu.Lock()
	defer jr.mu.Unlock()

	if _, exists := jr.jobs[name]; !exists {
		return fmt.Errorf("job '%s' not found", name)
	}

	delete(jr.jobs, name)

	logger.Info(ctx, "Job unregistered",
		logger.WithString("job", name))

	return nil
}

// ValidateAllSchedules validates all registered job schedules.
func (jr *JobRegistry) ValidateAllSchedules() error {
	jr.mu.RLock()
	defer jr.mu.RUnlock()

	var errors []string
	for name, job := range jr.jobs {
		if job.Schedule != nil {
			// Re-validate schedule
			_, err := jr.validator.ValidateSchedule(job.Schedule.Original)
			if err != nil {
				errors = append(errors, fmt.Sprintf("job '%s': %v", name, err))
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("schedule validation errors: %v", errors)
	}

	return nil
}

// getJobSchedule extracts schedule from job config.
func (jr *JobRegistry) getJobSchedule(jobConfig config.JobConfig) string {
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

// parseTimeout extracts timeout from job config.
func (jr *JobRegistry) parseTimeout(ctx context.Context, jobConfig config.JobConfig) time.Duration {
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
		logger.Warn(ctx, "Invalid timeout format, using no timeout",
			logger.WithString("timeout", timeoutStr),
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
