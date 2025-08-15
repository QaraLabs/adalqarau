package cron

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/tools/job_failure"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Constants for job execution management.
const (
	// ExecutionCleanupDelay is how long to keep execution records after completion.
	ExecutionCleanupDelay = 5 * time.Minute
)

// JobExecution represents a single job execution.
type JobExecution struct {
	JobID     string
	JobName   string
	StartTime time.Time
	EndTime   *time.Time
	Duration  *time.Duration
	Status    JobStatus
	Error     error
}

// JobStatus represents the status of a job execution.
type JobStatus string

const (
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusTimeout   JobStatus = "timeout"
	JobStatusCanceled  JobStatus = "canceled"
)

// ConcurrencyLimiter manages job concurrency limits.
type ConcurrencyLimiter struct {
	mu            sync.RWMutex
	running       map[string]int32 // job name -> current count
	maxGlobal     int32            // global max concurrent jobs
	currentGlobal int32            // current global count
}

// NewConcurrencyLimiter creates a new concurrency limiter.
func NewConcurrencyLimiter(maxGlobal int) *ConcurrencyLimiter {
	return &ConcurrencyLimiter{
		running:   make(map[string]int32),
		maxGlobal: int32(maxGlobal),
	}
}

// CanExecute checks if a job can be executed based on concurrency limits.
func (cl *ConcurrencyLimiter) CanExecute(jobName string, jobConfig config.JobConfig) bool {
	cl.mu.Lock()
	defer cl.mu.Unlock()

	// Check global limit
	if atomic.LoadInt32(&cl.currentGlobal) >= cl.maxGlobal {
		return false
	}

	// Check if job is singleton and already running
	if cl.isSingleton(jobConfig) && cl.running[jobName] > 0 {
		return false
	}

	return true
}

// AcquireSlot acquires a slot for job execution.
func (cl *ConcurrencyLimiter) AcquireSlot(jobName string) {
	cl.mu.Lock()
	defer cl.mu.Unlock()

	cl.running[jobName]++
	atomic.AddInt32(&cl.currentGlobal, 1)
}

// ReleaseSlot releases a slot after job completion.
func (cl *ConcurrencyLimiter) ReleaseSlot(jobName string) {
	cl.mu.Lock()
	defer cl.mu.Unlock()

	if cl.running[jobName] > 0 {
		cl.running[jobName]--
		atomic.AddInt32(&cl.currentGlobal, -1)
	}
}

// GetRunningCount returns the current running count for a job.
func (cl *ConcurrencyLimiter) GetRunningCount(jobName string) int32 {
	cl.mu.RLock()
	defer cl.mu.RUnlock()
	return cl.running[jobName]
}

// GetGlobalRunningCount returns the current global running count.
func (cl *ConcurrencyLimiter) GetGlobalRunningCount() int32 {
	return atomic.LoadInt32(&cl.currentGlobal)
}

// isSingleton checks if a job should run as singleton.
func (cl *ConcurrencyLimiter) isSingleton(jobConfig config.JobConfig) bool {
	switch config := jobConfig.(type) {
	case config.ConfigCronJobsProcessContractDiff:
		return config.Singleton
	case config.ConfigCronJobsProcessDumpingContracts:
		return config.Singleton
	case config.ConfigCronJobsProcessMinimalDumpingContracts:
		return config.Singleton
	case config.ConfigCronJobsProcessPairs:
		return config.Singleton
	case config.ConfigCronJobsProcessProblematicContracts:
		return config.Singleton
	case config.ConfigCronJobsProcessUnloadRequests:
		return config.Singleton
	case config.ConfigCronJobsResyncContracts:
		return config.Singleton
	case config.ConfigCronJobsSyncContracts:
		return config.Singleton
	case config.ConfigCronJobsTelegramBot:
		return config.Singleton
	default:
		return true // Default to singleton for safety
	}
}

// JobWrapper wraps job execution with timeout and concurrency control.
type JobWrapper struct {
	limiter        *ConcurrencyLimiter
	failureTracker *job_failure.FailureTracker
	executions     map[string]*JobExecution
	mu             sync.RWMutex
}

// NewJobWrapper creates a new job wrapper.
func NewJobWrapper(maxConcurrentJobs int, failureTracker *job_failure.FailureTracker) *JobWrapper {
	return &JobWrapper{
		limiter:        NewConcurrencyLimiter(maxConcurrentJobs),
		failureTracker: failureTracker,
		executions:     make(map[string]*JobExecution),
	}
}

// WrapJobWithLimits wraps a job handler with timeout and concurrency controls.
func (jw *JobWrapper) WrapJobWithLimits(
	jobName string,
	handler JobHandler,
	jobConfig config.JobConfig,
	timeout time.Duration,
) func(context.Context, *config.Config, *pgxpool.Pool) {
	return func(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) {
		jobID := uuid.New().String()

		// Check if job is dead-lettered
		if jw.failureTracker != nil && jw.failureTracker.IsDeadLettered(jobName) {
			logger.Warn(ctx, "Job is dead-lettered, skipping execution",
				logger.WithString("job", jobName),
				logger.WithString("job_id", jobID))
			return
		}

		// Check concurrency limits
		if !jw.limiter.CanExecute(jobName, jobConfig) {
			logger.Warn(ctx, "Job execution skipped due to concurrency limits",
				logger.WithString("job", jobName),
				logger.WithString("job_id", jobID),
				logger.WithInt("running_count", int(jw.limiter.GetRunningCount(jobName))),
				logger.WithInt("global_running", int(jw.limiter.GetGlobalRunningCount())))
			return
		}

		// Acquire slot
		jw.limiter.AcquireSlot(jobName)
		defer jw.limiter.ReleaseSlot(jobName)

		// Create execution record
		execution := &JobExecution{
			JobID:     jobID,
			JobName:   jobName,
			StartTime: time.Now(),
			Status:    JobStatusRunning,
		}

		jw.mu.Lock()
		jw.executions[jobID] = execution
		jw.mu.Unlock()

		defer func() {
			// Clean up execution record after some time
			go func() {
				time.Sleep(ExecutionCleanupDelay) // Keep for 5 minutes
				jw.mu.Lock()
				delete(jw.executions, jobID)
				jw.mu.Unlock()
			}()
		}()

		logger.Info(ctx, "Job execution started",
			logger.WithString("job", jobName),
			logger.WithString("job_id", jobID),
			logger.WithString("timeout", timeout.String()))

		// Execute with timeout if specified
		if timeout > 0 {
			jw.executeWithTimeout(ctx, jobName, jobID, handler, cfg, pool, timeout, execution)
		} else {
			jw.executeWithoutTimeout(ctx, jobName, jobID, handler, cfg, pool, execution)
		}
	}
}

// executeWithTimeout executes a job with timeout control.
func (jw *JobWrapper) executeWithTimeout(
	ctx context.Context,
	jobName, jobID string,
	handler JobHandler,
	cfg *config.Config,
	pool *pgxpool.Pool,
	timeout time.Duration,
	execution *JobExecution,
) {
	// Create timeout context
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Create a channel to signal completion
	done := make(chan struct{})
	var err error

	// Execute job in goroutine
	go func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("job panicked: %v", r)
				logger.Error(ctx, "Job panicked during execution",
					logger.WithString("job", jobName),
					logger.WithString("job_id", jobID),
					logger.WithString("panic", fmt.Sprintf("%v", r)))
			}
			close(done)
		}()

		handler(timeoutCtx, cfg, pool)
	}()

	// Wait for completion or timeout
	select {
	case <-done:
		jw.completeExecution(ctx, execution, err)
	case <-timeoutCtx.Done():
		if timeoutCtx.Err() == context.DeadlineExceeded {
			err = fmt.Errorf("job timed out after %v", timeout)
			execution.Status = JobStatusTimeout
		} else {
			err = fmt.Errorf("job canceled: %w", timeoutCtx.Err())
			execution.Status = JobStatusCanceled
		}
		jw.completeExecution(ctx, execution, err)

		// Record timeout as failure
		if jw.failureTracker != nil {
			record := &job_failure.FailureRecord{
				JobName:    jobName,
				JobID:      jobID,
				Error:      err,
				Timestamp:  time.Now(),
				AttemptNum: 1,
				MaxRetries: 1,
				IsFinal:    true,
			}
			jw.failureTracker.RecordFailure(ctx, record)
		}
	}
}

// executeWithoutTimeout executes a job without timeout control.
func (jw *JobWrapper) executeWithoutTimeout(
	ctx context.Context,
	jobName, jobID string,
	handler JobHandler,
	cfg *config.Config,
	pool *pgxpool.Pool,
	execution *JobExecution,
) {
	var err error

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("job panicked: %v", r)
			logger.Error(ctx, "Job panicked during execution",
				logger.WithString("job", jobName),
				logger.WithString("job_id", jobID),
				logger.WithString("panic", fmt.Sprintf("%v", r)))

			// Record panic as failure
			if jw.failureTracker != nil {
				record := &job_failure.FailureRecord{
					JobName:    jobName,
					JobID:      jobID,
					Error:      err,
					Timestamp:  time.Now(),
					AttemptNum: 1,
					MaxRetries: 1,
					IsFinal:    true,
				}
				jw.failureTracker.RecordFailure(ctx, record)
			}
		}
		jw.completeExecution(ctx, execution, err)
	}()

	handler(ctx, cfg, pool)
}

// completeExecution finalizes a job execution.
func (jw *JobWrapper) completeExecution(ctx context.Context, execution *JobExecution, err error) {
	now := time.Now()
	duration := now.Sub(execution.StartTime)

	execution.EndTime = &now
	execution.Duration = &duration
	execution.Error = err

	if err != nil && execution.Status == JobStatusRunning {
		execution.Status = JobStatusFailed
	} else if execution.Status == JobStatusRunning {
		execution.Status = JobStatusCompleted
	}

	logger.Info(ctx, "Job execution completed",
		logger.WithString("job", execution.JobName),
		logger.WithString("job_id", execution.JobID),
		logger.WithString("status", string(execution.Status)),
		logger.WithString("duration", duration.String()),
		logger.WithError(err))
}

// GetRunningExecutions returns currently running executions.
func (jw *JobWrapper) GetRunningExecutions() map[string]*JobExecution {
	jw.mu.RLock()
	defer jw.mu.RUnlock()

	result := make(map[string]*JobExecution)
	for id, exec := range jw.executions {
		if exec.Status == JobStatusRunning {
			result[id] = exec
		}
	}
	return result
}

// GetRecentExecutions returns recent executions (completed in last hour).
func (jw *JobWrapper) GetRecentExecutions() map[string]*JobExecution {
	jw.mu.RLock()
	defer jw.mu.RUnlock()

	result := make(map[string]*JobExecution)
	cutoff := time.Now().Add(-time.Hour)

	for id, exec := range jw.executions {
		if exec.EndTime != nil && exec.EndTime.After(cutoff) {
			result[id] = exec
		}
	}
	return result
}

// GetConcurrencyStats returns concurrency statistics.
func (jw *JobWrapper) GetConcurrencyStats() map[string]interface{} {
	jw.limiter.mu.RLock()
	defer jw.limiter.mu.RUnlock()

	stats := map[string]interface{}{
		"global_running": jw.limiter.GetGlobalRunningCount(),
		"global_limit":   jw.limiter.maxGlobal,
		"job_counts":     make(map[string]int32),
	}

	for job, count := range jw.limiter.running {
		if count > 0 {
			if jobCounts, ok := stats["job_counts"].(map[string]int32); ok {
				jobCounts[job] = count
			}
		}
	}

	return stats
}
