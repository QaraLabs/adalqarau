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
	// GracefulShutdownGracePeriod is how long to wait for a job to finish after timeout.
	// If the job completes cleanly during this period, it's not counted as a failure.
	GracefulShutdownGracePeriod = 30 * time.Second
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
	switch c := jobConfig.(type) {
	case config.ConfigCronJobsProcessContractDiff:
		return c.Singleton
	case config.ConfigCronJobsProcessDumpingContracts:
		return c.Singleton
	case config.ConfigCronJobsProcessMinimalDumpingContracts:
		return c.Singleton
	case config.ConfigCronJobsProcessPairs:
		return c.Singleton
	case config.ConfigCronJobsProcessProblematicContracts:
		return c.Singleton
	case config.ConfigCronJobsProcessUnloadRequests:
		return c.Singleton
	case config.ConfigCronJobsResyncContracts:
		return c.Singleton
	case config.ConfigCronJobsSyncContracts:
		return c.Singleton
	case config.ConfigCronJobsTelegramBot:
		return c.Singleton
	default:
		return true // Default to singleton for safety
	}
}

// JobWrapper wraps job execution with timeout and concurrency control.
type JobWrapper struct {
	limiter        *ConcurrencyLimiter
	failureTracker *job_failure.FailureTracker
	lockManager    *AdvisoryLockManager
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

// NewJobWrapperWithLockManager creates a new job wrapper with distributed lock support.
func NewJobWrapperWithLockManager(
	maxConcurrentJobs int,
	failureTracker *job_failure.FailureTracker,
	lockManager *AdvisoryLockManager,
) *JobWrapper {
	return &JobWrapper{
		limiter:        NewConcurrencyLimiter(maxConcurrentJobs),
		failureTracker: failureTracker,
		lockManager:    lockManager,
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

		// Pre-execution checks
		if !jw.canExecuteJob(ctx, jobName, jobID, jobConfig) {
			return
		}

		// Acquire distributed lock for singleton jobs
		lockReleaser := jw.acquireDistributedLock(ctx, jobName, jobID, jobConfig)
		if lockReleaser == nil && jw.lockManager != nil && jw.limiter.isSingleton(jobConfig) {
			return // Failed to acquire lock
		}
		if lockReleaser != nil {
			defer lockReleaser()
		}

		// Acquire local slot
		jw.limiter.AcquireSlot(jobName)
		defer jw.limiter.ReleaseSlot(jobName)

		// Create and track execution
		execution := jw.createExecution(jobID, jobName)
		defer jw.scheduleExecutionCleanup(jobID)

		logger.Info(ctx, "Job execution started",
			logger.WithString("job", jobName),
			logger.WithString("job_id", jobID),
			logger.WithString("timeout", timeout.String()))

		// Execute job with timeout enforcement if configured
		if timeout > 0 {
			jw.executeWithTimeout(ctx, jobName, jobID, handler, cfg, pool, execution, timeout)
		} else {
			jw.executeWithoutTimeout(ctx, jobName, jobID, handler, cfg, pool, execution)
		}
	}
}

// canExecuteJob checks if a job can be executed based on dead-letter and concurrency limits.
func (jw *JobWrapper) canExecuteJob(
	ctx context.Context,
	jobName, jobID string,
	jobConfig config.JobConfig,
) bool {
	// Check if job is dead-lettered
	if jw.failureTracker != nil && jw.failureTracker.IsDeadLettered(jobName) {
		logger.Warn(ctx, "Job is dead-lettered, skipping execution",
			logger.WithString("job", jobName),
			logger.WithString("job_id", jobID))
		return false
	}

	// Check concurrency limits
	if !jw.limiter.CanExecute(jobName, jobConfig) {
		logger.Warn(ctx, "Job execution skipped due to concurrency limits",
			logger.WithString("job", jobName),
			logger.WithString("job_id", jobID),
			logger.WithInt("running_count", int(jw.limiter.GetRunningCount(jobName))),
			logger.WithInt("global_running", int(jw.limiter.GetGlobalRunningCount())))
		return false
	}

	return true
}

// acquireDistributedLock attempts to acquire a distributed lock for singleton jobs.
// Returns a release function if lock was acquired, nil if lock acquisition failed or wasn't needed.
func (jw *JobWrapper) acquireDistributedLock(
	ctx context.Context,
	jobName, jobID string,
	jobConfig config.JobConfig,
) func() {
	if jw.lockManager == nil || !jw.limiter.isSingleton(jobConfig) {
		return nil
	}

	acquired, err := jw.lockManager.TryAcquireLock(ctx, jobName)
	if err != nil {
		logger.Error(ctx, "Failed to acquire advisory lock",
			logger.WithString("job", jobName),
			logger.WithString("job_id", jobID),
			logger.WithError(err))
		return nil
	}
	if !acquired {
		logger.Warn(ctx, "Job execution skipped - advisory lock held by another instance",
			logger.WithString("job", jobName),
			logger.WithString("job_id", jobID))
		return nil
	}

	// Return release function
	return func() {
		if releaseErr := jw.lockManager.ReleaseLock(ctx, jobName); releaseErr != nil {
			logger.Error(ctx, "Failed to release advisory lock",
				logger.WithString("job", jobName),
				logger.WithString("job_id", jobID),
				logger.WithError(releaseErr))
		}
	}
}

// createExecution creates and registers a new job execution.
func (jw *JobWrapper) createExecution(jobID, jobName string) *JobExecution {
	execution := &JobExecution{
		JobID:     jobID,
		JobName:   jobName,
		StartTime: time.Now(),
		Status:    JobStatusRunning,
	}

	jw.mu.Lock()
	jw.executions[jobID] = execution
	jw.mu.Unlock()

	return execution
}

// scheduleExecutionCleanup schedules cleanup of an execution record after a delay.
func (jw *JobWrapper) scheduleExecutionCleanup(jobID string) {
	go func() {
		time.Sleep(ExecutionCleanupDelay)
		jw.mu.Lock()
		delete(jw.executions, jobID)
		jw.mu.Unlock()
	}()
}

// recordJobFailure records a job failure if the failure tracker is enabled.
func (jw *JobWrapper) recordJobFailure(ctx context.Context, jobName, jobID string, err error) {
	if jw.failureTracker == nil {
		return
	}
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

// executeWithTimeout executes a job with timeout enforcement.
func (jw *JobWrapper) executeWithTimeout(
	ctx context.Context,
	jobName, jobID string,
	handler JobHandler,
	cfg *config.Config,
	pool *pgxpool.Pool,
	execution *JobExecution,
	timeout time.Duration,
) {
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		var err error
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("job panicked: %v", r)
				logger.Error(ctx, "Job panicked during execution",
					logger.WithString("job", jobName),
					logger.WithString("job_id", jobID),
					logger.WithString("panic", fmt.Sprintf("%v", r)))
			}
			done <- err
		}()
		handler(timeoutCtx, cfg, pool)
	}()

	select {
	case err := <-done:
		if err != nil {
			jw.recordJobFailure(ctx, jobName, jobID, err)
		}
		jw.completeExecution(ctx, execution, err)

	case <-timeoutCtx.Done():
		jw.handleJobTimeout(ctx, jobName, jobID, timeout, done, execution)
	}
}

// handleJobTimeout handles a job that has exceeded its timeout, giving it a grace period.
func (jw *JobWrapper) handleJobTimeout(
	ctx context.Context,
	jobName, jobID string,
	timeout time.Duration,
	done <-chan error,
	execution *JobExecution,
) {
	logger.Warn(ctx, "Job timeout reached, waiting for graceful shutdown",
		logger.WithString("job", jobName),
		logger.WithString("job_id", jobID),
		logger.WithString("timeout", timeout.String()),
		logger.WithString("grace_period", GracefulShutdownGracePeriod.String()))

	select {
	case err := <-done:
		if err == nil {
			// Job finished cleanly - don't record as failure
			logger.Info(ctx, "Job completed gracefully after timeout",
				logger.WithString("job", jobName),
				logger.WithString("job_id", jobID))
			jw.completeExecution(ctx, execution, nil)
			return
		}
		jw.recordJobFailure(ctx, jobName, jobID, err)
		jw.completeExecution(ctx, execution, err)

	case <-time.After(GracefulShutdownGracePeriod):
		execution.Status = JobStatusFailed
		timeoutErr := fmt.Errorf("job timed out after %s (grace period %s exhausted)",
			timeout, GracefulShutdownGracePeriod)
		logger.Error(ctx, "Job execution timed out",
			logger.WithString("job", jobName),
			logger.WithString("job_id", jobID),
			logger.WithString("timeout", timeout.String()))
		jw.recordJobFailure(ctx, jobName, jobID, timeoutErr)
		jw.completeExecution(ctx, execution, timeoutErr)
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
			jw.recordJobFailure(ctx, jobName, jobID, err)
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

	if err == nil && jw.failureTracker != nil {
		summary := jw.failureTracker.GetSummary(execution.JobName)
		if summary != nil && summary.FailureCount > 0 {
			jw.failureTracker.ResetJob(ctx, execution.JobName)
		}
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
