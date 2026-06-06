package job_failure

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// JobHandler represents the original job function signature.
type JobHandler func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool)

// WrappedJobHandler wraps a job handler with failure tracking.

// CreateFailureTrackingWrapper creates a job wrapper with failure tracking.

// JobExecutor provides a way to execute jobs with retry and failure tracking.
type JobExecutor struct {
	tracker    *FailureTracker
	maxRetries int
}

// NewJobExecutor creates a new job executor.

// ExecuteWithRetry executes a job with retry logic and failure tracking.
func (je *JobExecutor) ExecuteWithRetry(
	ctx context.Context,
	jobName string,
	jobID string,
	handler JobHandler,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "job_failure.JobExecutor.ExecuteWithRetry"

	// Check if job is dead-lettered
	if je.tracker.IsDeadLettered(jobName) {
		logger.Warn(ctx, "Job is dead-lettered, skipping execution",
			slog.String("operation", op),
			slog.String("job", jobName),
			slog.String("job_id", jobID))
		return fmt.Errorf("%s: job %s is dead-lettered", op, jobName)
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
			return fmt.Errorf("%s: job %s dead-lettered after %d failures", op, jobName, attempt)
		}

		// Don't delay after the last attempt
		if attempt < je.maxRetries {
			// Simple exponential backoff
			delay := time.Duration(attempt) * time.Second
			logger.Info(ctx, "Job failed, retrying after delay",
				slog.String("operation", op),
				slog.String("job", jobName),
				slog.String("job_id", jobID),
				slog.Int("attempt", attempt),
				slog.String("delay", delay.String()),
				logger.WithError(lastErr))

			select {
			case <-ctx.Done():
				return fmt.Errorf("%s: %w", op, ctx.Err())
			case <-time.After(delay):
			}
		}
	}

	return fmt.Errorf(
		"%s: job %s failed after %d attempts: %w",
		op,
		jobName,
		je.maxRetries,
		lastErr,
	)
}
