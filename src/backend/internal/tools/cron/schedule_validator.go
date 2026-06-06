package cron

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// Constants for schedule validation and jitter.
const (
	// DefaultMaxJitter is the maximum jitter allowed for schedules.
	DefaultMaxJitter = 5 * time.Minute
	// MinCronFieldCount is the minimum number of fields required in a cron expression.
	MinCronFieldCount = 5
	// SecondsPerMinute is the number of seconds in a minute.
	SecondsPerMinute = 60
	// MaxJitterOffsetDivisor is used to calculate maximum jitter offset.
	MaxJitterOffsetDivisor = 2
	// MaxJitterOffsetMinutes is the maximum jitter offset in minutes.
	MaxJitterOffsetMinutes = 5
)

// ValidatedSchedule represents a validated cron schedule with jitter support.
type ValidatedSchedule struct {
	Original    string
	WithJitter  string
	ParsedCron  cron.Schedule
	JitterRange time.Duration
}

// ScheduleValidator provides cron schedule validation and jitter functionality.
type ScheduleValidator struct {
	parser      cron.Parser
	maxJitter   time.Duration
	minInterval time.Duration
}

// NewScheduleValidator creates a new schedule validator.
func NewScheduleValidator() *ScheduleValidator {
	return &ScheduleValidator{
		parser: cron.NewParser(
			cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
		),
		maxJitter:   DefaultMaxJitter, // Maximum 5 minutes jitter
		minInterval: 1 * time.Minute,  // Minimum 1 minute between executions
	}
}

// ValidateSchedule validates a cron expression and returns a validated schedule.
func (sv *ScheduleValidator) ValidateSchedule(schedule string) (*ValidatedSchedule, error) {
	const op = "cron.ScheduleValidator.ValidateSchedule"

	if schedule == "" {
		return nil, fmt.Errorf("%s: %w", op, errors.New("schedule cannot be empty"))
	}

	// Parse the original schedule
	parsedSchedule, err := sv.parser.Parse(schedule)
	if err != nil {
		return nil, fmt.Errorf("%s: invalid cron schedule '%s': %w", op, schedule, err)
	}

	// Check if the schedule has a reasonable interval
	if err = sv.validateInterval(schedule, parsedSchedule); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Generate jittered version
	jitteredSchedule, jitterRange := sv.addJitter(schedule)

	// Parse jittered schedule to ensure it's valid
	parsedJittered, err := sv.parser.Parse(jitteredSchedule)
	if err != nil {
		// If jittered schedule is invalid, use original
		jitteredSchedule = schedule
		parsedJittered = parsedSchedule
		jitterRange = 0
	}

	return &ValidatedSchedule{
		Original:    schedule,
		WithJitter:  jitteredSchedule,
		ParsedCron:  parsedJittered,
		JitterRange: jitterRange,
	}, nil
}

// validateInterval checks if the schedule interval is reasonable.
func (sv *ScheduleValidator) validateInterval(schedule string, parsed cron.Schedule) error {
	now := time.Now()
	next1 := parsed.Next(now)
	next2 := parsed.Next(next1)

	interval := next2.Sub(next1)
	if interval < sv.minInterval {
		return fmt.Errorf(
			"schedule interval too frequent: %v (minimum: %v)",
			interval,
			sv.minInterval,
		)
	}

	// Check for some common problematic patterns
	if strings.Contains(schedule, "* * * * * *") {
		return errors.New("every-second schedule is not allowed")
	}

	return nil
}

// addJitter adds random jitter to a cron schedule to prevent thundering herd.
func (sv *ScheduleValidator) addJitter(schedule string) (string, time.Duration) {
	parts := strings.Fields(schedule)
	if len(parts) < MinCronFieldCount {
		return schedule, 0 // Cannot add jitter to malformed schedule
	}

	// Add jitter to minute field for schedules that run frequently
	if sv.shouldAddJitter(schedule) {
		return sv.applyJitterToParts(parts)
	}

	return schedule, 0
}

// applyJitterToParts applies jitter to cron schedule parts.
func (sv *ScheduleValidator) applyJitterToParts(parts []string) (string, time.Duration) {
	minutePart := parts[1]

	if minutePart == "*" {
		return sv.addSecondsJitter(parts)
	}

	if strings.Contains(minutePart, "*/") {
		return sv.addMinuteJitter(parts, minutePart)
	}

	return strings.Join(parts, " "), 0
}

// addSecondsJitter adds random seconds jitter for every-minute schedules.
func (sv *ScheduleValidator) addSecondsJitter(parts []string) (string, time.Duration) {
	randomSeconds := rand.IntN(SecondsPerMinute)
	parts[0] = strconv.Itoa(randomSeconds)
	jitterRange := time.Duration(randomSeconds) * time.Second
	return strings.Join(parts, " "), jitterRange
}

// addMinuteJitter adds random minute offset for interval schedules.
func (sv *ScheduleValidator) addMinuteJitter(
	parts []string,
	minutePart string,
) (string, time.Duration) {
	intervalStr := strings.TrimPrefix(minutePart, "*/")
	if intervalStr == minutePart {
		return strings.Join(parts, " "), 0
	}

	interval, err := strconv.Atoi(intervalStr)
	if err != nil || interval > 30 {
		return strings.Join(parts, " "), 0
	}

	maxOffset := min(interval/MaxJitterOffsetDivisor, MaxJitterOffsetMinutes)
	if maxOffset <= 0 {
		return strings.Join(parts, " "), 0
	}
	offset := rand.IntN(maxOffset)
	parts[1] = fmt.Sprintf("%d/%d", offset, interval)
	jitterRange := time.Duration(offset) * time.Minute
	return strings.Join(parts, " "), jitterRange
}

// shouldAddJitter determines if a schedule should have jitter applied.
func (sv *ScheduleValidator) shouldAddJitter(schedule string) bool {
	// Add jitter to high-frequency schedules (every minute or every few minutes)
	return strings.Contains(schedule, "*/1 ") ||
		strings.Contains(schedule, "*/2 ") ||
		strings.Contains(schedule, "*/5 ") ||
		strings.Contains(schedule, "*/10 ") ||
		strings.Contains(schedule, "* * * * *")
}

// GetNextRuns returns the next N execution times for a schedule.
func (sv *ScheduleValidator) GetNextRuns(schedule *ValidatedSchedule, n int) []time.Time {
	if schedule == nil || n <= 0 {
		return nil
	}

	var times []time.Time
	next := time.Now()

	for range n {
		next = schedule.ParsedCron.Next(next)
		times = append(times, next)
	}

	return times
}
