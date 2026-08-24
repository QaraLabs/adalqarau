package syncworker

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type fakeUnloadProcessor struct{ calls atomic.Int32 }

func (p *fakeUnloadProcessor) ProcessUnloadRequestsOnce(context.Context) (int, error) {
	p.calls.Add(1)
	return 1, nil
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
	for processor.calls.Load() < 2 {
		if time.Now().After(deadline) {
			t.Fatal("unload loop did not run")
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("unload loop did not stop")
	}
}

func TestRunUnloadRequestsLoopNoProcessor(t *testing.T) {
	t.Parallel()
	runUnloadRequestsLoop(context.Background(), time.Millisecond, nil)
}

func TestRunSyncPipelineLoopContinuesAfterError(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	var calls atomic.Int32
	done := make(chan struct{})
	go func() {
		runSyncPipelineLoop(ctx, time.Millisecond, "test", func(context.Context) (int, error) {
			if calls.Add(1) == 1 {
				return 0, errors.New("temporary")
			}
			return 0, nil
		})
		close(done)
	}()
	deadline := time.Now().Add(500 * time.Millisecond)
	for calls.Load() < 2 {
		if time.Now().After(deadline) {
			t.Fatal("worker loop stopped after error")
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-done
}
