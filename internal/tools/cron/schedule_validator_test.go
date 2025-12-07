package cron //nolint:testpackage // whitebox testing for internal functions

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewScheduleValidator(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	require.NotNil(t, validator)
	assert.Equal(t, DefaultMaxJitter, validator.maxJitter)
	assert.Equal(t, 1*time.Minute, validator.minInterval)
}

func TestValidateSchedule_ValidSchedules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		schedule string
	}{
		{
			name:     "every minute",
			schedule: "0 * * * * *",
		},
		{
			name:     "every 5 minutes",
			schedule: "0 */5 * * * *",
		},
		{
			name:     "every hour",
			schedule: "0 0 * * * *",
		},
		{
			name:     "daily at midnight",
			schedule: "0 0 0 * * *",
		},
		{
			name:     "weekly on Sunday",
			schedule: "0 0 0 * * 0",
		},
		{
			name:     "every 10 minutes",
			schedule: "0 */10 * * * *",
		},
		{
			name:     "at specific time",
			schedule: "0 30 14 * * *",
		},
		{
			name:     "cron descriptor @hourly",
			schedule: "@hourly",
		},
		{
			name:     "cron descriptor @daily",
			schedule: "@daily",
		},
	}

	validator := NewScheduleValidator()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result, err := validator.ValidateSchedule(tc.schedule)

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, tc.schedule, result.Original)
			assert.NotNil(t, result.ParsedCron)
		})
	}
}

func TestValidateSchedule_EmptySchedule(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	result, err := validator.ValidateSchedule("")

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "schedule cannot be empty")
}

func TestValidateSchedule_InvalidCronExpression(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		schedule string
	}{
		{
			name:     "invalid format",
			schedule: "invalid",
		},
		{
			name:     "too few fields",
			schedule: "* * *",
		},
		{
			name:     "invalid minute value",
			schedule: "0 60 * * * *",
		},
		{
			name:     "invalid hour value",
			schedule: "0 0 25 * * *",
		},
		{
			name:     "invalid day of month",
			schedule: "0 0 0 32 * *",
		},
	}

	validator := NewScheduleValidator()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result, err := validator.ValidateSchedule(tc.schedule)

			require.Error(t, err)
			assert.Nil(t, result)
			assert.Contains(t, err.Error(), "invalid cron schedule")
		})
	}
}

func TestValidateSchedule_TooFrequentSchedule(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	// Every second schedule
	result, err := validator.ValidateSchedule("* * * * * *")

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "schedule interval too frequent")
}

func TestValidateSchedule_JitterApplied(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		schedule       string
		expectJitter   bool
		jitterRangeMin time.Duration
		jitterRangeMax time.Duration
	}{
		{
			name:           "every minute gets seconds jitter",
			schedule:       "0 * * * * *",
			expectJitter:   true,
			jitterRangeMin: 0,
			jitterRangeMax: 59 * time.Second,
		},
		{
			name:           "every 5 minutes gets minute jitter",
			schedule:       "0 */5 * * * *",
			expectJitter:   true,
			jitterRangeMin: 0,
			jitterRangeMax: 2 * time.Minute,
		},
		{
			name:           "every 10 minutes gets minute jitter",
			schedule:       "0 */10 * * * *",
			expectJitter:   true,
			jitterRangeMin: 0,
			jitterRangeMax: 5 * time.Minute,
		},
		{
			name:         "hourly no jitter",
			schedule:     "0 0 * * * *",
			expectJitter: false,
		},
	}

	validator := NewScheduleValidator()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result, err := validator.ValidateSchedule(tc.schedule)

			require.NoError(t, err)
			require.NotNil(t, result)

			if tc.expectJitter {
				assert.GreaterOrEqual(t, result.JitterRange, tc.jitterRangeMin)
				assert.LessOrEqual(t, result.JitterRange, tc.jitterRangeMax)
			}
		})
	}
}

func TestShouldAddJitter(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		schedule string
		expected bool
	}{
		{
			name:     "every 1 minute",
			schedule: "*/1 * * * *",
			expected: true,
		},
		{
			name:     "every 2 minutes",
			schedule: "*/2 * * * *",
			expected: true,
		},
		{
			name:     "every 5 minutes",
			schedule: "*/5 * * * *",
			expected: true,
		},
		{
			name:     "every 10 minutes",
			schedule: "*/10 * * * *",
			expected: true,
		},
		{
			name:     "every minute wildcard",
			schedule: "* * * * *",
			expected: true,
		},
		{
			name:     "every 15 minutes",
			schedule: "*/15 * * * *",
			expected: false,
		},
		{
			name:     "every hour",
			schedule: "0 * * * *",
			expected: false,
		},
		{
			name:     "daily",
			schedule: "0 0 * * *",
			expected: false,
		},
	}

	validator := NewScheduleValidator()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := validator.shouldAddJitter(tc.schedule)

			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestAddJitter_MalformedSchedule(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	// Schedule with too few parts
	schedule, jitter := validator.addJitter("* *")

	assert.Equal(t, "* *", schedule)
	assert.Equal(t, time.Duration(0), jitter)
}

func TestAddJitter_NoJitterNeeded(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	schedule, jitter := validator.addJitter("0 0 * * * *")

	assert.Equal(t, "0 0 * * * *", schedule)
	assert.Equal(t, time.Duration(0), jitter)
}

func TestApplyJitterToParts_WildcardMinute(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	parts := []string{"0", "*", "*", "*", "*", "*"}
	result, jitter := validator.applyJitterToParts(parts)

	// Should have random seconds added
	assert.NotEmpty(t, result)
	assert.GreaterOrEqual(t, jitter, time.Duration(0))
	assert.LessOrEqual(t, jitter, 59*time.Second)
}

func TestApplyJitterToParts_IntervalMinute(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	parts := []string{"0", "*/10", "*", "*", "*", "*"}
	result, jitter := validator.applyJitterToParts(parts)

	assert.NotEmpty(t, result)
	assert.GreaterOrEqual(t, jitter, time.Duration(0))
	assert.LessOrEqual(t, jitter, 5*time.Minute)
}

func TestApplyJitterToParts_FixedMinute(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	parts := []string{"0", "30", "*", "*", "*", "*"}
	result, jitter := validator.applyJitterToParts(parts)

	assert.Equal(t, "0 30 * * * *", result)
	assert.Equal(t, time.Duration(0), jitter)
}

func TestAddMinuteJitter_LargeInterval(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	// Interval > 30, should not add jitter
	parts := []string{"0", "*/45", "*", "*", "*", "*"}
	result, jitter := validator.addMinuteJitter(parts, "*/45")

	assert.Equal(t, "0 */45 * * * *", result)
	assert.Equal(t, time.Duration(0), jitter)
}

func TestAddMinuteJitter_InvalidInterval(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	parts := []string{"0", "*/abc", "*", "*", "*", "*"}
	result, jitter := validator.addMinuteJitter(parts, "*/abc")

	assert.Equal(t, "0 */abc * * * *", result)
	assert.Equal(t, time.Duration(0), jitter)
}

func TestAddMinuteJitter_NoSlashPrefix(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	parts := []string{"0", "10", "*", "*", "*", "*"}
	result, jitter := validator.addMinuteJitter(parts, "10")

	assert.Equal(t, "0 10 * * * *", result)
	assert.Equal(t, time.Duration(0), jitter)
}

func TestGetNextRuns(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	schedule, err := validator.ValidateSchedule("0 0 * * * *") // Every hour
	require.NoError(t, err)

	runs := validator.GetNextRuns(schedule, 5)

	assert.Len(t, runs, 5)

	// Verify times are in order and approximately 1 hour apart
	for i := 1; i < len(runs); i++ {
		diff := runs[i].Sub(runs[i-1])
		assert.Equal(t, time.Hour, diff)
	}
}

func TestGetNextRuns_NilSchedule(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	runs := validator.GetNextRuns(nil, 5)

	assert.Nil(t, runs)
}

func TestGetNextRuns_ZeroCount(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	schedule, err := validator.ValidateSchedule("0 0 * * * *")
	require.NoError(t, err)

	runs := validator.GetNextRuns(schedule, 0)

	assert.Nil(t, runs)
}

func TestGetNextRuns_NegativeCount(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	schedule, err := validator.ValidateSchedule("0 0 * * * *")
	require.NoError(t, err)

	runs := validator.GetNextRuns(schedule, -1)

	assert.Nil(t, runs)
}

func TestValidatedSchedule_Fields(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	schedule, err := validator.ValidateSchedule("0 */5 * * * *")

	require.NoError(t, err)
	assert.Equal(t, "0 */5 * * * *", schedule.Original)
	assert.NotEmpty(t, schedule.WithJitter)
	assert.NotNil(t, schedule.ParsedCron)
}

func TestValidateInterval_ReasonableInterval(t *testing.T) {
	t.Parallel()

	validator := NewScheduleValidator()

	// Every 5 minutes is reasonable
	schedule, err := validator.ValidateSchedule("0 */5 * * * *")

	require.NoError(t, err)
	assert.NotNil(t, schedule)
}

func TestConstants(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 5*time.Minute, DefaultMaxJitter)
	assert.Equal(t, 5, MinCronFieldCount)
	assert.Equal(t, 60, SecondsPerMinute)
	assert.Equal(t, 2, MaxJitterOffsetDivisor)
	assert.Equal(t, 5, MaxJitterOffsetMinutes)
}
