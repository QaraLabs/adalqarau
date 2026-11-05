package admin

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
)

func TestFormatTimeIncludesTimezone(t *testing.T) {
	t.Parallel()

	value := time.Date(2026, time.August, 3, 13, 44, 32, 0, time.FixedZone("ALMT", 5*60*60))

	assert.Equal(t, "2026-08-03T08:44:32Z", formatTime(value))
}

func TestScheduledRunStatusSpeaksTheOldVocabulary(t *testing.T) {
	t.Parallel()

	for state, status := range map[string]string{
		adminmodel.JobStateAvailable: "pending",
		adminmodel.JobStateScheduled: "pending",
		adminmodel.JobStateRetryable: "pending",
		adminmodel.JobStateRunning:   "running",
		adminmodel.JobStateCompleted: "completed",
		adminmodel.JobStateCancelled: "failed",
		adminmodel.JobStateDiscarded: "failed",
	} {
		assert.Equalf(t, status, scheduledRunStatus(state), "state %s", state)
	}
}
