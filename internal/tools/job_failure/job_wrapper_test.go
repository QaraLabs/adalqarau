package job_failure_test

import (
	"testing"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/job_failure"
	"github.com/stretchr/testify/assert"
)

func TestFailureRecord_Fields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	err := assert.AnError

	record := &job_failure.FailureRecord{
		JobName:    "test-job",
		JobID:      "job-123",
		Error:      err,
		Timestamp:  now,
		AttemptNum: 2,
		MaxRetries: 5,
		IsFinal:    false,
	}

	assert.Equal(t, "test-job", record.JobName)
	assert.Equal(t, "job-123", record.JobID)
	assert.Equal(t, err, record.Error)
	assert.Equal(t, now, record.Timestamp)
	assert.Equal(t, 2, record.AttemptNum)
	assert.Equal(t, 5, record.MaxRetries)
	assert.False(t, record.IsFinal)
}

func TestFailureRecord_FinalAttempt(t *testing.T) {
	t.Parallel()

	record := &job_failure.FailureRecord{
		JobName:    "final-job",
		JobID:      "job-456",
		AttemptNum: 3,
		MaxRetries: 3,
		IsFinal:    true,
	}

	assert.True(t, record.IsFinal)
	assert.Equal(t, record.AttemptNum, record.MaxRetries)
}

func TestFailureRecord_WithError(t *testing.T) {
	t.Parallel()

	testErr := assert.AnError
	record := &job_failure.FailureRecord{
		JobName: "error-job",
		Error:   testErr,
	}

	assert.Equal(t, testErr, record.Error)
}

func TestJobExecutor_Type(t *testing.T) {
	t.Parallel()

	// Test that JobExecutor struct exists and can be created
	executor := &job_failure.JobExecutor{}
	assert.NotNil(t, executor)
}
