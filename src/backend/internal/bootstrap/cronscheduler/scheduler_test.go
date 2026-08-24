package cronscheduler

import (
	"testing"
	"time"
)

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
