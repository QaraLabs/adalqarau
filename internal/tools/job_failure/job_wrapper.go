package job_failure

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// JobHandler represents the original job function signature.
type JobHandler func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool)

// WrappedJobHandler wraps a job handler with failure tracking.
func WrappedJobHandler(
	tracker *FailureTracker,
	jobName string,
	handler JobHandler,
) JobHandler {
	return func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {
		jobID := uuid.New().String()
		start := time.Now()

		// Check if job is dead-lettered
		if tracker.IsDeadLettered(jobName) {
			logger.Warn(ctx, "Job is dead-lettered, skipping execution",
				logger.WithString("job", jobName),
				logger.WithString("job_id", jobID))
			return
		}

		defer func() {
			if r := recover(); r != nil {
				// Handle panic as a job failure
				err := fmt.Errorf("job panicked: %v", r)
				record := &FailureRecord{
					JobName:    jobName,
					JobID:      jobID,
					Error:      err,
					Timestamp:  time.Now(),
					AttemptNum: 1, // Panics are considered first attempt failures
					MaxRetries: 1,
					IsFinal:    true,
				}

				deadLettered := tracker.RecordFailure(ctx, record)
				if deadLettered {
					logger.Error(ctx, "Job dead-lettered after panic",
						logger.WithString("job", jobName),
						logger.WithString("job_id", jobID),
						logger.WithString("panic", fmt.Sprintf("%v", r)))
				}

				// Re-panic to maintain the original behavior for logging
				panic(r)
			}
		}()

		// Execute the job with error handling
		func() {
			defer func() {
				duration := time.Since(start)
				logger.Info(ctx, "Job execution completed",
					logger.WithString("job", jobName),
					logger.WithString("job_id", jobID),
					logger.WithString("duration", duration.String()))
			}()

			// This is where we would catch job-specific errors
			// For now, we'll execute the handler and catch any panics
			handler(ctx, cfg, pool)
		}()
	}
}

// CreateFailureTrackingWrapper creates a job wrapper with failure tracking.
func CreateFailureTrackingWrapper(
	ctx context.Context,
	tracker *FailureTracker,
	jobName string,
	handler JobHandler,
) func() {
	wrappedHandler := WrappedJobHandler(tracker, jobName, handler)

	return func() {
		// Execute with a timeout context if needed
		wrappedHandler(ctx, nil, nil)
	}
}

// JobExecutor provides a way to execute jobs with retry and failure tracking.
type JobExecutor struct {
	tracker    *FailureTracker
	maxRetries int
}

// NewJobExecutor creates a new job executor.
func NewJobExecutor(tracker *FailureTracker, maxRetries int) *JobExecutor {
	return &JobExecutor{
		tracker:    tracker,
		maxRetries: maxRetries,
	}
}

// ExecuteWithRetry executes a job with retry logic and failure tracking.
func (je *JobExecutor) ExecuteWithRetry(
	ctx context.Context,
	jobName string,
	jobID string,
	handler JobHandler,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	// Check if job is dead-lettered
	if je.tracker.IsDeadLettered(jobName) {
		logger.Warn(ctx, "Job is dead-lettered, skipping execution",
			logger.WithString("job", jobName),
			logger.WithString("job_id", jobID))
		return fmt.Errorf("job %s is dead-lettered", jobName)
	}

	var lastErr error
	for attempt := 1; attempt <= je.maxRetries; attempt++ {
		func() {
			defer func() {
				if r := recover(); r != nil {
					lastErr = fmt.Errorf("job panicked: %v", r)

					record := &FailureRecord{
						JobName:    jobName,
						JobID:      jobID,
						Error:      lastErr,
						Timestamp:  time.Now(),
						AttemptNum: attempt,
						MaxRetries: je.maxRetries,
						IsFinal:    attempt == je.maxRetries,
					}

					je.tracker.RecordFailure(ctx, record)
				}
			}()

			// Try to execute the job
			handler(ctx, cfg, pool)
			lastErr = nil // Success
		}()

		// If successful, return
		if lastErr == nil {
			return nil
		}

		// Record failure
		record := &FailureRecord{
			JobName:    jobName,
			JobID:      jobID,
			Error:      lastErr,
			Timestamp:  time.Now(),
			AttemptNum: attempt,
			MaxRetries: je.maxRetries,
			IsFinal:    attempt == je.maxRetries,
		}

		deadLettered := je.tracker.RecordFailure(ctx, record)
		if deadLettered {
			return fmt.Errorf("job %s dead-lettered after %d failures", jobName, attempt)
		}

		// Don't delay after the last attempt
		if attempt < je.maxRetries {
			// Simple exponential backoff
			delay := time.Duration(attempt) * time.Second
			logger.Info(ctx, "Job failed, retrying after delay",
				logger.WithString("job", jobName),
				logger.WithString("job_id", jobID),
				logger.WithInt("attempt", attempt),
				logger.WithString("delay", delay.String()),
				logger.WithError(lastErr))

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
	}

	return fmt.Errorf("job %s failed after %d attempts: %w", jobName, je.maxRetries, lastErr)
}
