package job_failure //nolint:testpackage // white-box testing requires access to internal fields

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	assert.NotNil(t, cfg)
	assert.Equal(t, defaultSummaryInterval, cfg.SummaryInterval)
	assert.Equal(t, defaultMaxFailureCount, cfg.MaxFailureCount)
	assert.Nil(t, cfg.TelegramAdapter)
}

func TestNewFailureTracker_WithDefaultConfig(t *testing.T) {
	tracker := NewFailureTracker(nil)

	require.NotNil(t, tracker)
	assert.NotNil(t, tracker.failures)
	assert.NotNil(t, tracker.summaries)
	assert.NotNil(t, tracker.deadLetterJobs)
	assert.Equal(t, defaultSummaryInterval, tracker.summaryInterval)
	assert.Equal(t, defaultMaxFailureCount, tracker.maxFailureCount)
}

func TestNewFailureTracker_WithCustomConfig(t *testing.T) {
	cfg := &Config{
		TelegramAdapter: nil,
		SummaryInterval: 30 * time.Minute,
		MaxFailureCount: 10,
	}

	tracker := NewFailureTracker(cfg)

	require.NotNil(t, tracker)
	assert.Equal(t, 30*time.Minute, tracker.summaryInterval)
	assert.Equal(t, 10, tracker.maxFailureCount)
}

func TestRecordFailure_FirstFailure(t *testing.T) {
	tracker := NewFailureTracker(nil)
	ctx := t.Context()

	record := &FailureRecord{
		JobName:    "test-job",
		JobID:      "job-123",
		Error:      errors.New("test error"),
		Timestamp:  time.Now(),
		AttemptNum: 1,
		MaxRetries: 3,
		IsFinal:    false,
	}

	deadLettered := tracker.RecordFailure(ctx, record)

	assert.False(t, deadLettered)
	assert.Len(t, tracker.failures["test-job"], 1)
	assert.NotNil(t, tracker.summaries["test-job"])
	assert.Equal(t, 1, tracker.summaries["test-job"].FailureCount)
}

func TestRecordFailure_MultipleFailures(t *testing.T) {
	cfg := &Config{
		MaxFailureCount: 3,
		SummaryInterval: 1 * time.Hour,
	}
	tracker := NewFailureTracker(cfg)
	ctx := t.Context()

	for i := 1; i <= 3; i++ {
		record := &FailureRecord{
			JobName:    "test-job",
			JobID:      "job-123",
			Error:      errors.New("test error"),
			Timestamp:  time.Now(),
			AttemptNum: i,
			MaxRetries: 3,
			IsFinal:    i == 3,
		}

		deadLettered := tracker.RecordFailure(ctx, record)

		if i < 3 {
			assert.False(t, deadLettered, "Should not be dead-lettered on attempt %d", i)
		} else {
			assert.True(t, deadLettered, "Should be dead-lettered on attempt %d", i)
		}
	}

	assert.Equal(t, 3, tracker.summaries["test-job"].FailureCount)
	assert.True(t, tracker.summaries["test-job"].DeadLetterred)
	assert.True(t, tracker.deadLetterJobs["test-job"])
}

func TestRecordFailure_AlreadyDeadLettered(t *testing.T) {
	tracker := NewFailureTracker(nil)
	ctx := t.Context()

	// Manually mark job as dead-lettered
	tracker.deadLetterJobs["test-job"] = true

	record := &FailureRecord{
		JobName:    "test-job",
		JobID:      "job-123",
		Error:      errors.New("test error"),
		Timestamp:  time.Now(),
		AttemptNum: 1,
		MaxRetries: 3,
		IsFinal:    false,
	}

	deadLettered := tracker.RecordFailure(ctx, record)

	assert.True(t, deadLettered)
	assert.Empty(t, tracker.failures["test-job"]) // Should not add new failures
}

func TestUpdateSummary_NewJob(t *testing.T) {
	tracker := NewFailureTracker(nil)

	timestamp := time.Now()
	record := &FailureRecord{
		JobName:    "new-job",
		JobID:      "job-456",
		Error:      errors.New("error message"),
		Timestamp:  timestamp,
		AttemptNum: 1,
		MaxRetries: 3,
		IsFinal:    false,
	}

	tracker.updateSummary(record)

	summary := tracker.summaries["new-job"]
	require.NotNil(t, summary)
	assert.Equal(t, "new-job", summary.JobName)
	assert.Equal(t, 1, summary.FailureCount)
	assert.Equal(t, timestamp, summary.FirstFailure)
	assert.Equal(t, timestamp, summary.LastFailure)
	assert.Len(t, summary.Errors, 1)
	assert.Equal(t, "error message", summary.Errors[0])
}

func TestUpdateSummary_ExistingJob(t *testing.T) {
	tracker := NewFailureTracker(nil)

	firstTime := time.Now()
	firstRecord := &FailureRecord{
		JobName:    "existing-job",
		Error:      errors.New("first error"),
		Timestamp:  firstTime,
		AttemptNum: 1,
	}
	tracker.updateSummary(firstRecord)

	secondTime := firstTime.Add(1 * time.Minute)
	secondRecord := &FailureRecord{
		JobName:    "existing-job",
		Error:      errors.New("second error"),
		Timestamp:  secondTime,
		AttemptNum: 2,
	}
	tracker.updateSummary(secondRecord)

	summary := tracker.summaries["existing-job"]
	require.NotNil(t, summary)
	assert.Equal(t, 2, summary.FailureCount)
	assert.Equal(t, firstTime, summary.FirstFailure)
	assert.Equal(t, secondTime, summary.LastFailure)
	assert.Len(t, summary.Errors, 2)
}

func TestUpdateSummary_DuplicateErrors(t *testing.T) {
	tracker := NewFailureTracker(nil)

	for range 3 {
		record := &FailureRecord{
			JobName:   "job-with-dupes",
			Error:     errors.New("same error"),
			Timestamp: time.Now(),
		}
		tracker.updateSummary(record)
	}

	summary := tracker.summaries["job-with-dupes"]
	require.NotNil(t, summary)
	assert.Equal(t, 3, summary.FailureCount)
	assert.Len(t, summary.Errors, 1) // Should only store unique errors
}

func TestUpdateSummary_MaxErrorsStored(t *testing.T) {
	tracker := NewFailureTracker(nil)

	// Add more than maxErrorsStored unique errors
	for i := range maxErrorsStored + 5 {
		record := &FailureRecord{
			JobName:   "job-many-errors",
			Error:     errors.New("error " + string(rune('A'+i))),
			Timestamp: time.Now(),
		}
		tracker.updateSummary(record)
	}

	summary := tracker.summaries["job-many-errors"]
	require.NotNil(t, summary)
	assert.Equal(t, maxErrorsStored+5, summary.FailureCount)
	assert.LessOrEqual(t, len(summary.Errors), maxErrorsStored)
}

func TestIsDeadLettered(t *testing.T) {
	tracker := NewFailureTracker(nil)

	assert.False(t, tracker.IsDeadLettered("unknown-job"))

	tracker.deadLetterJobs["known-job"] = true
	assert.True(t, tracker.IsDeadLettered("known-job"))
}

func TestGetSummary_ExistingJob(t *testing.T) {
	tracker := NewFailureTracker(nil)
	ctx := t.Context()

	record := &FailureRecord{
		JobName:   "test-job",
		JobID:     "job-123",
		Error:     errors.New("test error"),
		Timestamp: time.Now(),
	}
	tracker.RecordFailure(ctx, record)

	summary := tracker.GetSummary("test-job")

	require.NotNil(t, summary)
	assert.Equal(t, "test-job", summary.JobName)
	assert.Equal(t, 1, summary.FailureCount)
}

func TestGetSummary_NonExistingJob(t *testing.T) {
	tracker := NewFailureTracker(nil)

	summary := tracker.GetSummary("non-existing-job")

	assert.Nil(t, summary)
}

func TestGetSummary_ReturnsCopy(t *testing.T) {
	tracker := NewFailureTracker(nil)
	ctx := t.Context()

	record := &FailureRecord{
		JobName:   "test-job",
		Error:     errors.New("error"),
		Timestamp: time.Now(),
	}
	tracker.RecordFailure(ctx, record)

	summary1 := tracker.GetSummary("test-job")
	summary2 := tracker.GetSummary("test-job")

	// Modify summary1
	summary1.FailureCount = 999
	summary1.Errors = append(summary1.Errors, "new error")

	// summary2 should not be affected
	assert.Equal(t, 1, summary2.FailureCount)
}

func TestGetAllSummaries(t *testing.T) {
	tracker := NewFailureTracker(nil)
	ctx := t.Context()

	jobs := []string{"job1", "job2", "job3"}
	for _, jobName := range jobs {
		record := &FailureRecord{
			JobName:   jobName,
			Error:     errors.New("error"),
			Timestamp: time.Now(),
		}
		tracker.RecordFailure(ctx, record)
	}

	summaries := tracker.GetAllSummaries()

	assert.Len(t, summaries, 3)
	for _, jobName := range jobs {
		assert.Contains(t, summaries, jobName)
	}
}

func TestGetAllSummaries_ReturnsCopies(t *testing.T) {
	tracker := NewFailureTracker(nil)
	ctx := t.Context()

	record := &FailureRecord{
		JobName:   "test-job",
		Error:     errors.New("error"),
		Timestamp: time.Now(),
	}
	tracker.RecordFailure(ctx, record)

	summaries := tracker.GetAllSummaries()

	// Modify the returned summary
	summaries["test-job"].FailureCount = 999

	// Original should not be affected
	assert.Equal(t, 1, tracker.summaries["test-job"].FailureCount)
}

func TestResetJob(t *testing.T) {
	tracker := NewFailureTracker(nil)
	ctx := t.Context()

	// Add some failures
	record := &FailureRecord{
		JobName:   "test-job",
		Error:     errors.New("error"),
		Timestamp: time.Now(),
	}
	tracker.RecordFailure(ctx, record)
	tracker.deadLetterJobs["test-job"] = true

	// Reset the job
	tracker.ResetJob(ctx, "test-job")

	assert.Empty(t, tracker.failures["test-job"])
	assert.Nil(t, tracker.summaries["test-job"])
	assert.False(t, tracker.deadLetterJobs["test-job"])
}

func TestSendPeriodicSummary_NoTelegramAdapter(t *testing.T) {
	tracker := NewFailureTracker(nil)
	ctx := t.Context()

	err := tracker.SendPeriodicSummary(ctx)

	assert.NoError(t, err)
}

func TestSendPeriodicSummary_NoFailures(t *testing.T) {
	tracker := NewFailureTracker(nil)
	ctx := t.Context()

	err := tracker.SendPeriodicSummary(ctx)

	assert.NoError(t, err)
}

func TestFormatErrors(t *testing.T) {
	tracker := NewFailureTracker(nil)

	errors := []string{"error1", "error2", "error3"}
	formatted := tracker.formatErrors(errors)

	assert.Contains(t, formatted, "error1")
	assert.Contains(t, formatted, "error2")
	assert.Contains(t, formatted, "error3")
	assert.Contains(t, formatted, "•")
}

func TestFormatErrors_Empty(t *testing.T) {
	tracker := NewFailureTracker(nil)

	formatted := tracker.formatErrors([]string{})

	assert.Equal(t, "", formatted)
}
