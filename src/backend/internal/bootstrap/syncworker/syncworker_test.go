package syncworker

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
)

type fakeUnloadProcessor struct {
	calls atomic.Int32
}

func (p *fakeUnloadProcessor) ProcessUnloadRequestsOnce(context.Context) (int, error) {
	p.calls.Add(1)
	return 1, nil
}

func (p *fakeUnloadProcessor) Calls() int {
	return int(p.calls.Load())
}

func TestRunUnloadRequestsLoop(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	processor := &fakeUnloadProcessor{}

	done := make(chan struct{})
	go func() {
		runUnloadRequestsLoop(ctx, 10*time.Millisecond, processor)
		close(done)
	}()

	deadline := time.Now().Add(500 * time.Millisecond)
	for processor.Calls() < 2 {
		if time.Now().After(deadline) {
			t.Fatalf("expected at least 2 unload loop iterations, got %d", processor.Calls())
		}
		time.Sleep(5 * time.Millisecond)
	}

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("expected unload loop to stop after context cancel")
	}
}

func TestRunUnloadRequestsLoopNoProcessor(t *testing.T) {
	t.Parallel()

	runUnloadRequestsLoop(context.Background(), 10*time.Millisecond, nil)
}

func TestRunSyncPipelineLoop(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	results := []int{0, 1, 2}
	var processCalls atomic.Int64

	loopDone := make(chan struct{})
	go func() {
		runSyncPipelineLoop(
			ctx,
			5*time.Millisecond,
			"test_loop",
			func(context.Context) (int, error) {
				call := int(processCalls.Add(1)) - 1
				if call >= len(results) {
					return 0, nil
				}
				return results[call], nil
			},
		)
		close(loopDone)
	}()

	deadline := time.Now().Add(500 * time.Millisecond)
	for processCalls.Load() < 3 {
		if time.Now().After(deadline) {
			cancel()
			t.Fatalf("expected at least 3 loop iterations, got %d", processCalls.Load())
		}
		time.Sleep(5 * time.Millisecond)
	}

	cancel()

	select {
	case <-loopDone:
	case <-time.After(time.Second):
		t.Fatal("expected sync pipeline loop to stop after context cancel")
	}

	if processCalls.Load() < 2 {
		t.Fatalf("expected at least 2 loop iterations, got %d", processCalls.Load())
	}
}

func TestRunSyncPipelineLoopStopsOnError(t *testing.T) {
	t.Parallel()

	processCalls := atomic.Int64{}
	loopDone := make(chan struct{})

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		runSyncPipelineLoop(
			ctx,
			5*time.Millisecond,
			"test_loop_error",
			func(context.Context) (int, error) {
				call := processCalls.Add(1)
				if call == 1 {
					return 0, errors.New("temporary")
				}
				return 0, nil
			},
		)
		close(loopDone)
	}()

	deadline := time.Now().Add(500 * time.Millisecond)
	for processCalls.Load() < 2 {
		if time.Now().After(deadline) {
			t.Fatalf("expected loop to continue after first error")
		}
		time.Sleep(5 * time.Millisecond)
	}

	cancel()
	select {
	case <-loopDone:
	case <-time.After(time.Second):
		t.Fatal("expected sync pipeline loop to stop")
	}

	if processCalls.Load() < 2 {
		t.Fatalf("expected loop to continue after error, got %d calls", processCalls.Load())
	}
}

func TestScheduledRunBackoffIsBounded(t *testing.T) {
	t.Parallel()
	tests := []struct {
		attempt int
		want    time.Duration
	}{
		{attempt: 1, want: time.Minute},
		{attempt: 2, want: 2 * time.Minute},
		{attempt: 4, want: 8 * time.Minute},
		{attempt: 8, want: 15 * time.Minute},
	}
	for _, tt := range tests {
		if got := scheduledRunBackoff(tt.attempt); got != tt.want {
			t.Fatalf("attempt %d backoff = %s, want %s", tt.attempt, got, tt.want)
		}
	}
}

func TestRunScheduledRunOnceSkipsWhenLockUnavailable(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{}
	repo := &fakeScheduledRunRepository{
		claimResult: scheduledrun.Run{
			ID:      101,
			JobName: "process_joint_bidders",
		},
	}
	lockManager := &fakeScheduledRunLockManager{
		tryResult: false,
	}

	processed, err := runScheduledRunOnce(
		context.Background(),
		cfg,
		repo,
		cronjobs.Dependencies{},
		lockManager,
		"worker-1",
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if processed != 0 {
		t.Fatalf("expected no processed rows, got %d", processed)
	}
	if repo.claimCalls.Load() != 1 {
		t.Fatalf("expected 1 claim call, got %d", repo.claimCalls.Load())
	}
	if repo.completeCalls.Load() != 0 {
		t.Fatalf("expected 0 complete calls, got %d", repo.completeCalls.Load())
	}
	if repo.failCalls.Load() != 0 {
		t.Fatalf("expected 0 fail calls, got %d", repo.failCalls.Load())
	}
	if repo.deferCalls.Load() != 1 {
		t.Fatalf("expected 1 defer call, got %d", repo.deferCalls.Load())
	}
}

func TestRunScheduledRunOnceDefersWhenLockErrors(t *testing.T) {
	t.Parallel()

	lockErr := errors.New("advisory lock failure")
	cfg := &config.Config{}
	repo := &fakeScheduledRunRepository{
		claimResult: scheduledrun.Run{
			ID:      102,
			JobName: "process_joint_bidders",
		},
	}
	lockManager := &fakeScheduledRunLockManager{
		tryErr: lockErr,
	}

	processed, err := runScheduledRunOnce(
		context.Background(),
		cfg,
		repo,
		cronjobs.Dependencies{},
		lockManager,
		"worker-1",
	)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, lockErr) {
		t.Fatalf("expected lock error to be returned, got %v", err)
	}
	if processed != 0 {
		t.Fatalf("expected no processed rows, got %d", processed)
	}
	if repo.claimCalls.Load() != 1 {
		t.Fatalf("expected 1 claim call, got %d", repo.claimCalls.Load())
	}
	if repo.completeCalls.Load() != 0 {
		t.Fatalf("expected 0 complete calls, got %d", repo.completeCalls.Load())
	}
	if repo.failCalls.Load() != 0 {
		t.Fatalf("expected 0 fail calls, got %d", repo.failCalls.Load())
	}
	if repo.deferCalls.Load() != 1 {
		t.Fatalf("expected 1 defer call, got %d", repo.deferCalls.Load())
	}
}

type fakeScheduledRunRepository struct {
	claimResult   scheduledrun.Run
	claimErr      error
	completeErr   error
	failErr       error
	claimCalls    atomic.Int32
	completeCalls atomic.Int32
	failCalls     atomic.Int32
	extendCalls   atomic.Int32
	deferCalls    atomic.Int32
}

func (r *fakeScheduledRunRepository) Claim(_ context.Context, _ string, _ time.Duration) (scheduledrun.Run, bool, error) {
	r.claimCalls.Add(1)
	if r.claimErr != nil {
		return scheduledrun.Run{}, false, r.claimErr
	}
	return r.claimResult, true, nil
}

func (r *fakeScheduledRunRepository) Complete(_ context.Context, _ scheduledrun.Run) error {
	r.completeCalls.Add(1)
	return r.completeErr
}

func (r *fakeScheduledRunRepository) ExtendLease(_ context.Context, _ scheduledrun.Run, _ time.Duration) error {
	r.extendCalls.Add(1)
	return nil
}

func (r *fakeScheduledRunRepository) Fail(_ context.Context, _ scheduledrun.Run, _ error, _ time.Duration) error {
	r.failCalls.Add(1)
	return r.failErr
}

func (r *fakeScheduledRunRepository) FailPermanent(_ context.Context, _ scheduledrun.Run, _ error) error {
	r.failCalls.Add(1)
	return r.failErr
}

func (r *fakeScheduledRunRepository) Defer(_ context.Context, _ scheduledrun.Run, _ time.Duration) error {
	r.deferCalls.Add(1)
	return nil
}

type fakeScheduledRunLock struct {
	releaseCalls atomic.Int32
	releaseErr   error
}

func (l *fakeScheduledRunLock) Release(_ context.Context) error {
	l.releaseCalls.Add(1)
	return l.releaseErr
}

type fakeScheduledRunLockManager struct {
	tryResult  bool
	tryErr     error
	releaseErr error
}

func (m *fakeScheduledRunLockManager) TryAcquireJobLock(_ context.Context, _ string) (advisoryJobLock, bool, error) {
	if m.tryErr != nil {
		return nil, false, m.tryErr
	}
	if !m.tryResult {
		return nil, false, nil
	}
	lock := &fakeScheduledRunLock{
		releaseErr: m.releaseErr,
	}
	return lock, true, nil
}
