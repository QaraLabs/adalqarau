package jobs

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func almaty(t *testing.T) *time.Location {
	t.Helper()
	location, err := time.LoadLocation("Asia/Almaty")
	require.NoError(t, err)
	return location
}

func TestScheduleIsEvaluatedInItsZoneWhateverTheCallersZone(t *testing.T) {
	t.Parallel()

	location := almaty(t)
	schedule, err := parseSchedule("0 0 23 * * *", location)
	require.NoError(t, err)

	// River's enqueuer asks in UTC. 23:00 in Almaty is 18:00 UTC.
	next := schedule.Next(time.Date(2026, time.November, 3, 12, 0, 0, 0, time.UTC))
	assert.Equal(t, time.Date(2026, time.November, 3, 18, 0, 0, 0, time.UTC), next.UTC())
}

func TestParseScheduleRejectsSubMinuteSchedules(t *testing.T) {
	t.Parallel()

	_, err := parseSchedule("*/30 * * * * *", time.UTC)
	require.ErrorContains(t, err, "too frequent")
}

func TestDueOccurrence(t *testing.T) {
	t.Parallel()

	location := almaty(t)
	nightly, err := parseSchedule("0 0 23 * * *", location)
	require.NoError(t, err)
	night := time.Date(2026, time.November, 3, 23, 0, 0, 0, location)

	tests := []struct {
		name    string
		now     time.Time
		catchUp time.Duration
		want    time.Time
		due     bool
	}{
		{"fires on time", night, 5 * time.Hour, night, true},
		{"fires a moment early", night.Add(-time.Second), 5 * time.Hour, night, true},
		{"starts within the window", night.Add(3 * time.Hour), 5 * time.Hour, night, true},
		{"starts after the window", night.Add(6 * time.Hour), 5 * time.Hour, time.Time{}, false},
		{"starts long before the night", night.Add(-10 * time.Hour), 5 * time.Hour, time.Time{}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, due := dueOccurrence(nightly, test.now, test.catchUp)
			assert.Equal(t, test.due, due)
			if test.due {
				assert.True(t, test.want.Equal(got), "got %s, want %s", got, test.want)
			}
		})
	}
}

func TestDueOccurrenceWithoutCatchUpIsTheFiringTime(t *testing.T) {
	t.Parallel()

	schedule, err := parseSchedule("0 */10 * * * *", time.UTC)
	require.NoError(t, err)
	now := time.Date(2026, time.November, 3, 12, 10, 0, 500, time.UTC)

	got, due := dueOccurrence(schedule, now, 0)
	assert.True(t, due)
	assert.Equal(t, now.Truncate(time.Second), got)
}

func TestRetryBackoffSpreadsSourceAttemptsFurther(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 5*time.Minute, retryBackoff(QueueSync, 1))
	assert.Equal(t, 30*time.Minute, retryBackoff(QueueIngest, 4))
	assert.Equal(t, time.Minute, retryBackoff(QueueMaintenance, 1))
	assert.Equal(t, 15*time.Minute, retryBackoff(QueueAnalysis, 9))
}
