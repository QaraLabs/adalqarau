package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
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

	start := time.Now()
	for {
		if processor.Calls() >= 2 {
			break
		}
		if time.Since(start) > 500*time.Millisecond {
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
	triggerCh := make(chan struct{}, 1)
	processor := &analyticsRealtimeProcessor{triggerCh: triggerCh, doneCh: make(chan struct{})}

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
			processor,
		)
		close(loopDone)
	}()

	select {
	case <-triggerCh:
	case <-time.After(500 * time.Millisecond):
		cancel()
		t.Fatal("expected analytics trigger after non-zero processed work")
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
			nil,
		)
		close(loopDone)
	}()

	deadline := time.Now().Add(500 * time.Millisecond)
	for {
		if processCalls.Load() >= 2 {
			break
		}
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
