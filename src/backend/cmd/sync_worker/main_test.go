package main

import (
	"context"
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
