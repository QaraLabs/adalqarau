package syncpipeline

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
)

func TestProcessArchivalContractTaskPagesStopsAfterLimit(t *testing.T) {
	t.Parallel()

	callCount := 0
	fetch := func(_ context.Context, _ config.Config, _ int, cursorAfter int64) (contractservice.SyncPageResult, error) {
		callCount++
		if cursorAfter == 0 {
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: 11,
				Synced:     2,
				TrdBuyIDs:  []int64{123, 456},
			}, nil
		}

		return contractservice.SyncPageResult{
			Done:       false,
			NextCursor: 22,
			Synced:     3,
			TrdBuyIDs:  []int64{789},
		}, nil
	}

	checkpointCalls := 0
	checkpoint := func(_ context.Context, _ int64, _ int64, _ int) error {
		checkpointCalls++
		return nil
	}

	_, err := processArchivalContractTaskPages(
		context.Background(),
		config.Config{},
		archivalTask{ID: 1, FinYear: 2020},
		1,
		fetch,
		func(_ context.Context, _ []int64) error { return nil },
		checkpoint,
		func(_ context.Context, _ int64) error { return nil },
		func(_ context.Context, _ int64) error { return nil },
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 1 {
		t.Fatalf("expected 1 fetch call, got %d", callCount)
	}
	if checkpointCalls != 1 {
		t.Fatalf("expected 1 checkpoint call, got %d", checkpointCalls)
	}
}

func TestProcessArchivalContractTaskPagesKeepsTaskClaimableAfterPartialBatch(t *testing.T) {
	t.Parallel()

	callCount := 0
	fetch := func(_ context.Context, _ config.Config, _ int, cursorAfter int64) (contractservice.SyncPageResult, error) {
		callCount++
		switch callCount {
		case 1:
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: cursorAfter + 10,
				Synced:     2,
				TrdBuyIDs:  []int64{1},
			}, nil
		case 2:
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: cursorAfter + 20,
				Synced:     3,
				TrdBuyIDs:  []int64{2},
			}, nil
		default:
			t.Fatalf("unexpected fetch call %d", callCount)
			return contractservice.SyncPageResult{}, nil
		}
	}

	checkpointCalls := 0
	releaseCalls := 0
	completeCalls := 0
	pages, err := processArchivalContractTaskPages(
		context.Background(),
		config.Config{},
		archivalTask{ID: 4, FinYear: 2023},
		2,
		fetch,
		func(_ context.Context, _ []int64) error { return nil },
		func(_ context.Context, _ int64, _ int64, _ int) error {
			checkpointCalls++
			return nil
		},
		func(_ context.Context, _ int64) error {
			releaseCalls++
			return nil
		},
		func(_ context.Context, _ int64) error {
			completeCalls++
			return nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pages != 2 {
		t.Fatalf("expected 2 pages processed, got %d", pages)
	}
	if callCount != 2 {
		t.Fatalf("expected 2 fetch calls, got %d", callCount)
	}
	if checkpointCalls != 2 {
		t.Fatalf("expected checkpoint on each processed page, got %d", checkpointCalls)
	}
	if releaseCalls != 1 {
		t.Fatalf("expected one release after the bounded page batch, got %d", releaseCalls)
	}
	if completeCalls != 0 {
		t.Fatalf(
			"expected no complete calls when task continues in next batch, got %d",
			completeCalls,
		)
	}
}

func TestProcessArchivalContractTaskPagesReturnsDoneTaskWhenLimitExceeded(t *testing.T) {
	t.Parallel()

	completeCalls := 0
	enqueueCalls := 0
	callCount := 0
	fetch := func(_ context.Context, _ config.Config, _ int, _ int64) (contractservice.SyncPageResult, error) {
		callCount++
		if callCount == 1 {
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: 11,
				Synced:     2,
				TrdBuyIDs:  []int64{123},
			}, nil
		}
		return contractservice.SyncPageResult{
			Done:      true,
			Synced:    3,
			TrdBuyIDs: []int64{456},
		}, nil
	}

	pages, err := processArchivalContractTaskPages(
		context.Background(),
		config.Config{},
		archivalTask{ID: 2, FinYear: 2021, CursorAfter: 5},
		2,
		fetch,
		func(_ context.Context, ids []int64) error {
			enqueueCalls++
			if len(ids) != 0 && ids[0] == 123 {
				return nil
			}
			return nil
		},
		func(_ context.Context, _ int64, _ int64, _ int) error { return nil },
		func(_ context.Context, _ int64) error { return nil },
		func(_ context.Context, _ int64) error {
			completeCalls++
			return nil
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pages != 2 {
		t.Fatalf("expected 2 pages processed, got %d", pages)
	}
	if callCount != 2 {
		t.Fatalf("expected 2 fetch calls, got %d", callCount)
	}
	if enqueueCalls != 1 {
		t.Fatalf("expected 1 enqueue call, got %d", enqueueCalls)
	}
	if completeCalls != 1 {
		t.Fatalf("expected 1 complete call, got %d", completeCalls)
	}
}

func TestProcessArchivalContractTaskPagesReturnsErrorFromFetchAndKeepsProgress(t *testing.T) {
	t.Parallel()

	fetchErr := errors.New("boom")
	callCount := 0
	fetch := func(_ context.Context, _ config.Config, _ int, _ int64) (contractservice.SyncPageResult, error) {
		callCount++
		if callCount == 1 {
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: 11,
				Synced:     2,
				TrdBuyIDs:  []int64{1},
			}, nil
		}
		return contractservice.SyncPageResult{}, fetchErr
	}

	checkpointCalls := 0
	_, err := processArchivalContractTaskPages(
		context.Background(),
		config.Config{},
		archivalTask{ID: 3, FinYear: 2022},
		5,
		fetch,
		func(_ context.Context, _ []int64) error { return nil },
		func(_ context.Context, _ int64, _ int64, _ int) error {
			checkpointCalls++
			return nil
		},
		func(_ context.Context, _ int64) error { return nil },
		func(_ context.Context, _ int64) error { return nil },
	)

	if !errors.Is(err, fetchErr) {
		t.Fatalf("expected fetch error, got %v", err)
	}
	if callCount != 2 {
		t.Fatalf("expected 2 fetch calls, got %d", callCount)
	}
	if checkpointCalls != 1 {
		t.Fatalf("expected 1 checkpoint call before failing, got %d", checkpointCalls)
	}
}
