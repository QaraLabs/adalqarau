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

type countingSchedule struct {
	calls int
	next  time.Time
}

func (s *countingSchedule) Next(time.Time) time.Time {
	s.calls++
	return s.next
}

func TestMissedOccurrenceDueIsConstantWorkAfterLongOutage(t *testing.T) {
	now := time.Date(2026, 8, 1, 10, 17, 0, 0, time.UTC)
	schedule := &countingSchedule{next: now.Add(-10 * 365 * 24 * time.Hour)}
	if !missedOccurrenceDue(schedule, time.Time{}, now) {
		t.Fatal("expected a missed occurrence")
	}
	if schedule.calls != 1 {
		t.Fatalf("schedule.Next calls = %d, want 1", schedule.calls)
	}
}
