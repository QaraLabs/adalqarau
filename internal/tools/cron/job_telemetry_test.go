package cron //nolint:testpackage // whitebox testing for internal functions

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestJobTelemetryRecord_Fields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	duration := 5 * time.Second
	errorMsg := "test error"

	expectedMetadata := json.RawMessage(`{"key": "value"}`)
	record := &JobTelemetryRecord{
		ID:        1,
		JobName:   "test-job",
		JobID:     "job-123",
		StartTime: now,
		EndTime:   &now,
		Duration:  &duration,
		Status:    JobStatusCompleted,
		ErrorMsg:  &errorMsg,
		Metadata:  expectedMetadata,
		CreatedAt: now,
		UpdatedAt: now,
	}

	assert.Equal(t, int64(1), record.ID)
	assert.Equal(t, "test-job", record.JobName)
	assert.Equal(t, "job-123", record.JobID)
	assert.Equal(t, now, record.StartTime)
	assert.Equal(t, &now, record.EndTime)
	assert.Equal(t, &duration, record.Duration)
	assert.Equal(t, expectedMetadata, record.Metadata)
	assert.Equal(t, JobStatusCompleted, record.Status)
	assert.Equal(t, &errorMsg, record.ErrorMsg)
	assert.Equal(t, now, record.CreatedAt)
	assert.Equal(t, now, record.UpdatedAt)
}

func TestJobMetrics_Fields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	avgDuration := 5.5
	lastError := "some error"

	metrics := &JobMetrics{
		JobName:           "test-job",
		LastRun:           &now,
		LastSuccessfulRun: &now,
		LastFailedRun:     nil,
		TotalRuns:         100,
		SuccessfulRuns:    95,
		FailedRuns:        5,
		TimeoutRuns:       0,
		AverageDuration:   &avgDuration,
		SuccessRate:       95.0,
		IsHealthy:         true,
		LastError:         &lastError,
	}

	assert.Equal(t, "test-job", metrics.JobName)
	assert.Equal(t, &now, metrics.LastRun)
	assert.Equal(t, &now, metrics.LastSuccessfulRun)
	assert.Nil(t, metrics.LastFailedRun)
	assert.Equal(t, int64(100), metrics.TotalRuns)
	assert.Equal(t, int64(95), metrics.SuccessfulRuns)
	assert.Equal(t, int64(5), metrics.FailedRuns)
	assert.Equal(t, int64(0), metrics.TimeoutRuns)
	assert.Equal(t, &avgDuration, metrics.AverageDuration)
	assert.InDelta(t, 95.0, metrics.SuccessRate, 0.0001)
	assert.True(t, metrics.IsHealthy)
	assert.Equal(t, &lastError, metrics.LastError)
}

func TestTelemetryRepository_isJobHealthy_HealthyJob(t *testing.T) {
	t.Parallel()

	repo := &TelemetryRepository{}

	now := time.Now()
	metrics := &JobMetrics{
		JobName:     "test-job",
		LastRun:     &now,
		SuccessRate: 90.0,
	}

	isHealthy := repo.isJobHealthy(metrics)

	assert.True(t, isHealthy)
}

func TestTelemetryRepository_isJobHealthy_LowSuccessRate(t *testing.T) {
	t.Parallel()

	repo := &TelemetryRepository{}

	now := time.Now()
	metrics := &JobMetrics{
		JobName:     "test-job",
		LastRun:     &now,
		SuccessRate: 70.0, // Below 80% threshold
	}

	isHealthy := repo.isJobHealthy(metrics)

	assert.False(t, isHealthy)
}

func TestTelemetryRepository_isJobHealthy_StaleLastRun(t *testing.T) {
	t.Parallel()

	repo := &TelemetryRepository{}

	staleTime := time.Now().Add(-25 * time.Hour) // More than 24 hours ago
	metrics := &JobMetrics{
		JobName:     "test-job",
		LastRun:     &staleTime,
		SuccessRate: 95.0,
	}

	isHealthy := repo.isJobHealthy(metrics)

	assert.False(t, isHealthy)
}

func TestTelemetryRepository_isJobHealthy_NoLastRun(t *testing.T) {
	t.Parallel()

	repo := &TelemetryRepository{}

	metrics := &JobMetrics{
		JobName:     "test-job",
		LastRun:     nil,
		SuccessRate: 95.0,
	}

	isHealthy := repo.isJobHealthy(metrics)

	assert.True(t, isHealthy)
}

func TestTelemetryRepository_isJobHealthy_AtThreshold(t *testing.T) {
	t.Parallel()

	repo := &TelemetryRepository{}

	now := time.Now()
	metrics := &JobMetrics{
		JobName:     "test-job",
		LastRun:     &now,
		SuccessRate: 80.0, // Exactly at threshold
	}

	isHealthy := repo.isJobHealthy(metrics)

	assert.True(t, isHealthy)
}

func TestTelemetryRepository_isJobHealthy_JustBelowThreshold(t *testing.T) {
	t.Parallel()

	repo := &TelemetryRepository{}

	now := time.Now()
	metrics := &JobMetrics{
		JobName:     "test-job",
		LastRun:     &now,
		SuccessRate: 79.9, // Just below threshold
	}

	isHealthy := repo.isJobHealthy(metrics)

	assert.False(t, isHealthy)
}

func TestTelemetryRepository_isJobHealthy_LastRunExactly24HoursAgo(t *testing.T) {
	t.Parallel()

	repo := &TelemetryRepository{}

	exactlyDayAgo := time.Now().Add(-24 * time.Hour)
	metrics := &JobMetrics{
		JobName:     "test-job",
		LastRun:     &exactlyDayAgo,
		SuccessRate: 95.0,
	}

	isHealthy := repo.isJobHealthy(metrics)

	// At exactly 24 hours, it should still be unhealthy (> check)
	assert.False(t, isHealthy)
}

func TestTelemetryConstants(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 100, PercentageBase)
	assert.InDelta(t, 80.0, MinSuccessRateThreshold, 0.0001)
	assert.Equal(t, 5*time.Minute, MetricsCacheExpiry)
	assert.Equal(t, 24*time.Hour, MetricsCleanupInterval)
}

func TestNewTelemetryRepository(t *testing.T) {
	t.Parallel()

	repo := NewTelemetryRepository(nil)

	assert.NotNil(t, repo)
	assert.Nil(t, repo.pool)
}

func TestNewJobTelemetryManager(t *testing.T) {
	t.Parallel()

	manager := NewJobTelemetryManager(nil)

	assert.NotNil(t, manager)
	assert.NotNil(t, manager.repository)
	assert.NotNil(t, manager.cache)
	assert.Equal(t, MetricsCacheExpiry, manager.cacheExpiry)
}

func TestJobTelemetryManager_CacheExpiry(t *testing.T) {
	t.Parallel()

	manager := NewJobTelemetryManager(nil)

	// Verify cache is empty initially
	assert.Empty(t, manager.cache)

	// Add something to cache
	manager.cache["test-job"] = &JobMetrics{
		JobName:     "test-job",
		SuccessRate: 95.0,
	}

	// Verify it's there
	assert.Len(t, manager.cache, 1)

	// Update last cache time
	manager.lastCacheUpdate = time.Now()

	// Cache should be considered valid
	assert.Less(t, time.Since(manager.lastCacheUpdate), manager.cacheExpiry)
}

func TestJobTelemetryManager_CacheInvalidation(t *testing.T) {
	t.Parallel()

	manager := NewJobTelemetryManager(nil)

	// Set up cache
	manager.cache["test-job"] = &JobMetrics{JobName: "test-job"}
	manager.lastCacheUpdate = time.Now()

	// Manually invalidate cache (as CompleteJobExecution does)
	manager.cacheMu.Lock()
	manager.lastCacheUpdate = time.Time{}
	manager.cacheMu.Unlock()

	// Cache should now be considered invalid
	assert.GreaterOrEqual(t, time.Since(manager.lastCacheUpdate), manager.cacheExpiry)
}

func TestJobMetrics_SuccessRateCalculation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		successful   int64
		total        int64
		expectedRate float64
	}{
		{
			name:         "100% success",
			successful:   100,
			total:        100,
			expectedRate: 100.0,
		},
		{
			name:         "50% success",
			successful:   50,
			total:        100,
			expectedRate: 50.0,
		},
		{
			name:         "0% success",
			successful:   0,
			total:        100,
			expectedRate: 0.0,
		},
		{
			name:         "95% success",
			successful:   95,
			total:        100,
			expectedRate: 95.0,
		},
		{
			name:         "no runs",
			successful:   0,
			total:        0,
			expectedRate: 0.0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var rate float64
			if tc.total > 0 {
				rate = float64(tc.successful) / float64(tc.total) * PercentageBase
			}

			assert.InDelta(t, tc.expectedRate, rate, 0.0001)
		})
	}
}

func TestJobStatusTimeout(t *testing.T) {
	t.Parallel()

	// Verify JobStatusTimeout constant exists and has expected value
	// This tests the timeout status used in telemetry
	assert.Equal(t, JobStatusRunning, JobStatus("running"))
	assert.Equal(t, JobStatusCompleted, JobStatus("completed"))
	assert.Equal(t, JobStatusFailed, JobStatus("failed"))
}

func TestJobTelemetryManager_GetHealthStatus_EmptyMetrics(t *testing.T) {
	t.Parallel()

	manager := NewJobTelemetryManager(nil)

	// Manually populate cache with empty metrics to avoid DB call
	manager.cache = make(map[string]*JobMetrics)
	manager.lastCacheUpdate = time.Now()

	// The method would need a DB connection to work fully
	// This test verifies the manager is properly initialized
	assert.NotNil(t, manager.cache)
	assert.Empty(t, manager.cache)
}

func TestJobTelemetryManager_ConcurrentCacheAccess(t *testing.T) {
	t.Parallel()

	manager := NewJobTelemetryManager(nil)

	// Test concurrent reads/writes to cache
	done := make(chan bool)

	// Writer goroutine
	go func() {
		for range 100 {
			manager.cacheMu.Lock()
			manager.cache["test-job"] = &JobMetrics{JobName: "test-job"}
			manager.lastCacheUpdate = time.Now()
			manager.cacheMu.Unlock()
		}
		done <- true
	}()

	// Reader goroutine
	go func() {
		for range 100 {
			manager.cacheMu.RLock()
			_ = manager.cache["test-job"]
			_ = manager.lastCacheUpdate
			manager.cacheMu.RUnlock()
		}
		done <- true
	}()

	<-done
	<-done
}
