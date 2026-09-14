package cronscheduler

import (
	"testing"
	"time"

	robfigcron "github.com/robfig/cron/v3"
)

func TestParseSchedule(t *testing.T) {
	t.Parallel()
	location := time.FixedZone("UTC+5", 5*60*60)
	now := time.Date(2026, 9, 14, 12, 0, 0, 0, location)
	for _, tc := range []struct {
		schedule string
		next     time.Time
	}{
		{"0 * * * * *", now.Add(time.Minute)},
		{"0 */5 * * * *", now.Add(5 * time.Minute)},
		{"@hourly", now.Add(time.Hour)},
		{"0 0 0 * * *", time.Date(2026, 9, 15, 0, 0, 0, 0, location)},
		{"invalid", time.Time{}},
		{"* * * * * *", time.Time{}},
		{"@every 30s", time.Time{}},
		{"0 60 * * * *", time.Time{}},
	} {
		t.Run(tc.schedule, func(t *testing.T) {
			t.Parallel()
			parsed, err := parseSchedule(tc.schedule, now)
			if tc.next.IsZero() {
				if err == nil {
					t.Fatal("invalid schedule accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := parsed.Next(now); !got.Equal(tc.next) {
				t.Fatalf("next = %s, want %s", got, tc.next)
			}
			scheduler := robfigcron.New(robfigcron.WithLocation(location))
			id := scheduler.Schedule(parsed, robfigcron.FuncJob(func() {}))
			if got := scheduler.Entry(id).Schedule.Next(now); !got.Equal(tc.next) {
				t.Fatalf("registered next = %s, want %s", got, tc.next)
			}
		})
	}
}

func TestScheduledOccurrenceIsStableAcrossSchedulerReplicas(t *testing.T) {
	first := scheduledOccurrence(time.Date(2026, 8, 1, 10, 15, 1, 0, time.UTC))
	second := scheduledOccurrence(time.Date(2026, 8, 1, 10, 15, 58, 0, time.UTC))
	if !first.Equal(second) {
		t.Fatalf("occurrences differ: %s != %s", first, second)
	}
}

func TestScheduledRunBackoffIsBounded(t *testing.T) {
	tests := map[int]time.Duration{
		1: time.Minute,
		2: 2 * time.Minute,
		4: 8 * time.Minute,
		8: 15 * time.Minute,
	}
	for attempt, want := range tests {
		if got := scheduledRunBackoff(attempt); got != want {
			t.Fatalf("attempt %d backoff = %s, want %s", attempt, got, want)
		}
	}
}
