package jobs

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

func TestRetryBackoffSpreadsIngestAttemptsAcrossAnOutage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		queue   string
		attempt int
		want    time.Duration
	}{
		{cronjobs.QueueIngest, 1, 5 * time.Minute},
		{cronjobs.QueueIngest, 2, 15 * time.Minute},
		{cronjobs.QueueIngest, 3, 30 * time.Minute},
		{cronjobs.QueueIngest, 9, 30 * time.Minute},
		{cronjobs.QueueAnalysis, 0, time.Minute},
		{cronjobs.QueueAnalysis, 1, time.Minute},
		{cronjobs.QueueAnalysis, 3, 4 * time.Minute},
		{cronjobs.QueueAnalysis, 5, 15 * time.Minute},
		{cronjobs.QueueMaintenance, 40, 15 * time.Minute},
	}
	for _, tt := range tests {
		if got := retryBackoff(tt.queue, tt.attempt); got != tt.want {
			t.Errorf("retryBackoff(%s, %d) = %s, want %s", tt.queue, tt.attempt, got, tt.want)
		}
	}
}

func TestFingerprintChangesWithEveryInput(t *testing.T) {
	t.Parallel()

	state := scheduledrunrepo.InputState{Generation: 7, ConfigHash: "abc"}
	monday := time.Date(2026, 10, 5, 18, 0, 0, 0, time.UTC)
	base := fingerprintOf("indicator", state, 11, monday)

	if got := fingerprintOf("indicator", state, 11, monday.Add(3*24*time.Hour)); got != base {
		t.Error("a later night of the same ISO week with unchanged inputs must keep the fingerprint")
	}
	changed := map[string]string{
		"another job":             fingerprintOf("other", state, 11, monday),
		"new ingested data":       fingerprintOf("indicator", scheduledrunrepo.InputState{Generation: 8, ConfigHash: "abc"}, 11, monday),
		"changed business config": fingerprintOf("indicator", scheduledrunrepo.InputState{Generation: 7, ConfigHash: "abd"}, 11, monday),
		"recomputed dependency":   fingerprintOf("indicator", state, 12, monday),
		"next ISO week":           fingerprintOf("indicator", state, 11, monday.Add(7*24*time.Hour)),
	}
	for reason, fingerprint := range changed {
		if fingerprint == base {
			t.Errorf("%s must change the fingerprint", reason)
		}
	}
}

func TestParseScheduleRejectsSubMinuteIntervals(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	if _, err := parseSchedule("0 15 7-22 * * *", now); err != nil {
		t.Fatalf("hourly schedule rejected: %v", err)
	}
	if _, err := parseSchedule("*/10 * * * * *", now); err == nil {
		t.Fatal("ten-second schedule accepted")
	}
	if _, err := parseSchedule("not a schedule", now); err == nil {
		t.Fatal("invalid schedule accepted")
	}
}

type heartbeatLedger struct {
	runLedger
	errs  chan error
	beats atomic.Int32
}

func (l *heartbeatLedger) ExtendHeartbeat(context.Context, scheduledrunrepo.Run) error {
	l.beats.Add(1)
	select {
	case err := <-l.errs:
		return err
	default:
		return nil
	}
}

func TestHeartbeatStopsTheHandlerOnlyWhenTheRunIsLost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantCancel bool
	}{
		{name: "a failed write is tolerated", err: errors.New("connection reset")},
		{name: "a lost binding stops the handler", err: scheduledrunrepo.ErrRunNotBound, wantCancel: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ledger := &heartbeatLedger{errs: make(chan error, 1)}
			ledger.errs <- tt.err
			worker := &runWorker{logger: slog.New(slog.DiscardHandler), runs: ledger, heartbeatEvery: 5 * time.Millisecond}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var cancelled atomic.Bool
			done := make(chan struct{})
			go worker.heartbeat(ctx, func() { cancelled.Store(true); cancel() }, scheduledrunrepo.Run{ID: 1}, done)

			deadline := time.Now().Add(2 * time.Second)
			for ledger.beats.Load() < 3 && !cancelled.Load() && time.Now().Before(deadline) {
				time.Sleep(5 * time.Millisecond)
			}
			cancel()
			<-done
			if cancelled.Load() != tt.wantCancel {
				t.Fatalf("handler cancelled = %v, want %v", cancelled.Load(), tt.wantCancel)
			}
		})
	}
}

type failingStartLedger struct{ runLedger }

func (failingStartLedger) Start(context.Context, int64, int64, string) (scheduledrunrepo.Run, bool, error) {
	return scheduledrunrepo.Run{}, false, errors.New("connection refused")
}

func TestRunThatCannotStartDoesNotSpendAnAttempt(t *testing.T) {
	t.Parallel()

	worker := &runWorker{logger: slog.New(slog.DiscardHandler), runs: failingStartLedger{}, busyDelay: time.Second}
	err := worker.Work(t.Context(), &river.Job[RunArgs]{
		JobRow: &rivertype.JobRow{ID: 1, Attempt: 1, MaxAttempts: 1},
		Args:   RunArgs{RunID: 7, JobName: "job"},
	})
	// A snooze leaves River's attempt count alone; a plain error would discard
	// this single-attempt job while its run still shows no attempt.
	if _, snoozed := errors.AsType[*river.JobSnoozeError](err); !snoozed {
		t.Fatalf("Work() = %v, want a snooze", err)
	}
}
