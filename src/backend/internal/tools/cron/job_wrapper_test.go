package cron

import (
	"sync"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewConcurrencyLimiter(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(10)

	require.NotNil(t, limiter)
	assert.NotNil(t, limiter.running)
	assert.Equal(t, int32(10), limiter.maxGlobal)
	assert.Equal(t, int32(0), limiter.currentGlobal)
}

func TestConcurrencyLimiter_CanExecute_WithinLimits(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(5)
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Singleton: false,
	}

	canExecute := limiter.CanExecute("test-job", jobConfig)

	assert.True(t, canExecute)
}

func TestConcurrencyLimiter_CanExecute_GlobalLimitReached(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(2)
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Singleton: false,
	}

	// Acquire 2 slots (max)
	limiter.AcquireSlot("job1")
	limiter.AcquireSlot("job2")

	canExecute := limiter.CanExecute("job3", jobConfig)

	assert.False(t, canExecute)
}

func TestConcurrencyLimiter_CanExecute_SingletonAlreadyRunning(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(10)
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Singleton: true,
	}

	limiter.AcquireSlot("singleton-job")

	canExecute := limiter.CanExecute("singleton-job", jobConfig)

	assert.False(t, canExecute)
}

func TestConcurrencyLimiter_CanExecute_NonSingletonCanRunMultiple(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(10)
	jobConfig := config.ConfigCronJobsProcessContractDiff{
		Singleton: false,
	}

	limiter.AcquireSlot("non-singleton-job")

	canExecute := limiter.CanExecute("non-singleton-job", jobConfig)

	assert.True(t, canExecute)
}

func TestConcurrencyLimiter_AcquireSlot(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(10)

	assert.Equal(t, int32(0), limiter.GetRunningCount("test-job"))
	assert.Equal(t, int32(0), limiter.GetGlobalRunningCount())

	limiter.AcquireSlot("test-job")

	assert.Equal(t, int32(1), limiter.GetRunningCount("test-job"))
	assert.Equal(t, int32(1), limiter.GetGlobalRunningCount())

	limiter.AcquireSlot("test-job")

	assert.Equal(t, int32(2), limiter.GetRunningCount("test-job"))
	assert.Equal(t, int32(2), limiter.GetGlobalRunningCount())
}

func TestConcurrencyLimiter_ReleaseSlot(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(10)

	limiter.AcquireSlot("test-job")
	limiter.AcquireSlot("test-job")

	assert.Equal(t, int32(2), limiter.GetRunningCount("test-job"))
	assert.Equal(t, int32(2), limiter.GetGlobalRunningCount())

	limiter.ReleaseSlot("test-job")

	assert.Equal(t, int32(1), limiter.GetRunningCount("test-job"))
	assert.Equal(t, int32(1), limiter.GetGlobalRunningCount())

	limiter.ReleaseSlot("test-job")

	assert.Equal(t, int32(0), limiter.GetRunningCount("test-job"))
	assert.Equal(t, int32(0), limiter.GetGlobalRunningCount())
}

func TestConcurrencyLimiter_ReleaseSlot_NeverNegative(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(10)

	// Try to release without acquiring
	limiter.ReleaseSlot("test-job")

	assert.Equal(t, int32(0), limiter.GetRunningCount("test-job"))
	assert.Equal(t, int32(0), limiter.GetGlobalRunningCount())
}

func TestConcurrencyLimiter_GetRunningCount_UnknownJob(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(10)

	count := limiter.GetRunningCount("unknown-job")

	assert.Equal(t, int32(0), count)
}

func TestConcurrencyLimiter_isSingleton_AllJobTypes(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(10)

	testCases := []struct {
		name      string
		config    config.JobConfig
		singleton bool
	}{
		{
			name:      "ProcessContractDiff singleton",
			config:    config.ConfigCronJobsProcessContractDiff{Singleton: true},
			singleton: true,
		},
		{
			name:      "ProcessContractDiff non-singleton",
			config:    config.ConfigCronJobsProcessContractDiff{Singleton: false},
			singleton: false,
		},
		{
			name:      "ProcessDumpingContracts singleton",
			config:    config.ConfigCronJobsProcessDumpingContracts{Singleton: true},
			singleton: true,
		},
		{
			name:      "ProcessFrequentCobiddersPairs singleton",
			config:    config.ConfigCronJobsProcessFrequentCobiddersPairs{Singleton: true},
			singleton: true,
		},
		{
			name:      "ProcessFrequentCobiddersTriples singleton",
			config:    config.ConfigCronJobsProcessFrequentCobiddersTriples{Singleton: true},
			singleton: true,
		},
		{
			name:      "ProcessMinimalDumpingContracts singleton",
			config:    config.ConfigCronJobsProcessMinimalDumpingContracts{Singleton: true},
			singleton: true,
		},
		{
			name:      "ProcessPairs singleton",
			config:    config.ConfigCronJobsProcessPairs{Singleton: true},
			singleton: true,
		},
		{
			name:      "ProcessProblematicContracts singleton",
			config:    config.ConfigCronJobsProcessProblematicContracts{Singleton: true},
			singleton: true,
		},
		{
			name:      "ProcessUnloadRequests singleton",
			config:    config.ConfigCronJobsProcessUnloadRequests{Singleton: true},
			singleton: true,
		},
		{
			name:      "ProcessAnalytics singleton",
			config:    config.ConfigCronJobsProcessAnalytics{Singleton: true},
			singleton: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := limiter.isSingleton(tc.config)

			assert.Equal(t, tc.singleton, result)
		})
	}
}

func TestConcurrencyLimiter_ConcurrentAccess(t *testing.T) {
	t.Parallel()

	limiter := NewConcurrencyLimiter(100)
	var wg sync.WaitGroup

	// Simulate concurrent access
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			jobName := "job"
			limiter.AcquireSlot(jobName)
			time.Sleep(time.Millisecond)
			limiter.ReleaseSlot(jobName)
		}()
	}

	wg.Wait()

	assert.Equal(t, int32(0), limiter.GetGlobalRunningCount())
}

func TestNewJobWrapper(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)

	require.NotNil(t, wrapper)
	assert.NotNil(t, wrapper.limiter)
	assert.NotNil(t, wrapper.executions)
	assert.Nil(t, wrapper.failureTracker)
}

func TestJobWrapper_GetRunningExecutions_Empty(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)

	running := wrapper.GetRunningExecutions()

	assert.Empty(t, running)
}

func TestJobWrapper_GetRecentExecutions_Empty(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)

	recent := wrapper.GetRecentExecutions()

	assert.Empty(t, recent)
}

func TestJobWrapper_GetConcurrencyStats(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)

	stats := wrapper.GetConcurrencyStats()

	require.NotNil(t, stats)
	assert.Equal(t, int32(0), stats["global_running"])
	assert.Equal(t, int32(10), stats["global_limit"])
	assert.NotNil(t, stats["job_counts"])
}

func TestJobWrapper_GetConcurrencyStats_WithRunningJobs(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)
	wrapper.limiter.AcquireSlot("test-job")

	stats := wrapper.GetConcurrencyStats()

	assert.Equal(t, int32(1), stats["global_running"])
	jobCounts, ok := stats["job_counts"].(map[string]int32)
	require.True(t, ok)
	assert.Equal(t, int32(1), jobCounts["test-job"])
}

func TestJobExecution_Fields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	duration := 5 * time.Second
	endTime := now.Add(duration)

	exec := &JobExecution{
		JobID:     "test-123",
		JobName:   "test-job",
		StartTime: now,
		EndTime:   &endTime,
		Duration:  &duration,
		Status:    JobStatusCompleted,
		Error:     nil,
	}

	assert.Equal(t, "test-123", exec.JobID)
	assert.Equal(t, "test-job", exec.JobName)
	assert.Equal(t, now, exec.StartTime)
	assert.Equal(t, &endTime, exec.EndTime)
	assert.Equal(t, &duration, exec.Duration)
	assert.Equal(t, JobStatusCompleted, exec.Status)
	assert.NoError(t, exec.Error)
}

func TestJobStatus_Constants(t *testing.T) {
	t.Parallel()

	assert.Equal(t, JobStatusRunning, JobStatus("running"))
	assert.Equal(t, JobStatusCompleted, JobStatus("completed"))
	assert.Equal(t, JobStatusFailed, JobStatus("failed"))
}

func TestExecutionCleanupDelay_Constant(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 5*time.Minute, ExecutionCleanupDelay)
}

func TestJobWrapper_completeExecution_Success(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)
	ctx := t.Context()

	execution := &JobExecution{
		JobID:     "test-123",
		JobName:   "test-job",
		StartTime: time.Now().Add(-5 * time.Second),
		Status:    JobStatusRunning,
	}

	wrapper.completeExecution(ctx, execution, nil)

	assert.Equal(t, JobStatusCompleted, execution.Status)
	assert.NotNil(t, execution.EndTime)
	assert.NotNil(t, execution.Duration)
	assert.NoError(t, execution.Error)
}

func TestJobWrapper_completeExecution_WithError(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)
	ctx := t.Context()

	execution := &JobExecution{
		JobID:     "test-123",
		JobName:   "test-job",
		StartTime: time.Now().Add(-5 * time.Second),
		Status:    JobStatusRunning,
	}

	testErr := assert.AnError

	wrapper.completeExecution(ctx, execution, testErr)

	assert.Equal(t, JobStatusFailed, execution.Status)
	assert.NotNil(t, execution.EndTime)
	assert.NotNil(t, execution.Duration)
	assert.Equal(t, testErr, execution.Error)
}

func TestJobWrapper_completeExecution_AlreadyFailed(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)
	ctx := t.Context()

	execution := &JobExecution{
		JobID:     "test-123",
		JobName:   "test-job",
		StartTime: time.Now().Add(-5 * time.Second),
		Status:    JobStatusFailed, // Already failed (e.g., timeout)
	}

	wrapper.completeExecution(ctx, execution, nil)

	// Status should remain failed
	assert.Equal(t, JobStatusFailed, execution.Status)
}

func TestJobWrapper_GetRunningExecutions_FiltersCorrectly(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)

	now := time.Now()
	endTime := now.Add(-time.Minute)

	wrapper.executions["running-1"] = &JobExecution{
		JobID:   "running-1",
		Status:  JobStatusRunning,
		EndTime: nil,
	}
	wrapper.executions["completed-1"] = &JobExecution{
		JobID:   "completed-1",
		Status:  JobStatusCompleted,
		EndTime: &endTime,
	}
	wrapper.executions["failed-1"] = &JobExecution{
		JobID:   "failed-1",
		Status:  JobStatusFailed,
		EndTime: &endTime,
	}

	running := wrapper.GetRunningExecutions()

	assert.Len(t, running, 1)
	assert.Contains(t, running, "running-1")
}

func TestJobWrapper_GetRecentExecutions_FiltersCorrectly(t *testing.T) {
	t.Parallel()

	wrapper := NewJobWrapper(10, nil)

	now := time.Now()
	recentEndTime := now.Add(-30 * time.Minute)
	oldEndTime := now.Add(-2 * time.Hour)

	wrapper.executions["recent-1"] = &JobExecution{
		JobID:   "recent-1",
		Status:  JobStatusCompleted,
		EndTime: &recentEndTime,
	}
	wrapper.executions["old-1"] = &JobExecution{
		JobID:   "old-1",
		Status:  JobStatusCompleted,
		EndTime: &oldEndTime,
	}
	wrapper.executions["running-1"] = &JobExecution{
		JobID:   "running-1",
		Status:  JobStatusRunning,
		EndTime: nil,
	}

	recent := wrapper.GetRecentExecutions()

	assert.Len(t, recent, 1)
	assert.Contains(t, recent, "recent-1")
}
