package syncing

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
)

type batchConfig struct{}

func (batchConfig) GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error) {
	return serviceconfig.BusinessConfig{ContractSyncPipelineEnabled: true}, nil
}

type pausingConfig struct{ calls int }

func (c *pausingConfig) GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error) {
	c.calls++
	return serviceconfig.BusinessConfig{ContractSyncPipelineEnabled: c.calls == 1}, nil
}

type pausingRepository struct {
	Repository
	checkpointed, released bool
}

func (r *pausingRepository) EnqueueTenderParticipants(context.Context, []syncpipeline.TenderObservation) error {
	return nil
}
func (r *pausingRepository) CheckpointChunk(context.Context, syncpipeline.Chunk, int64, int) error {
	r.checkpointed = true
	return nil
}
func (r *pausingRepository) ReleaseChunk(context.Context, syncpipeline.Chunk) error {
	r.released = true
	return nil
}

type onePageIngestion struct {
	ContractIngestion
	calls int
}

func (i *onePageIngestion) FetchAndSaveContractsPage(context.Context, time.Time, time.Time, int64) (syncpipeline.SyncPageResult, error) {
	i.calls++
	return syncpipeline.SyncPageResult{NextCursor: 1, Synced: 1}, nil
}

func TestProcessChunkReleasesAfterCheckpointOnPause(t *testing.T) {
	cfg := &pausingConfig{}
	repository := &pausingRepository{}
	ingestion := &onePageIngestion{}
	s := &Service{logger: slog.New(slog.DiscardHandler), cfgRepo: cfg, repository: repository, ingestion: ingestion}
	if err := s.processChunk(t.Context(), chunk{ID: 1}); err != nil {
		t.Fatal(err)
	}
	if ingestion.calls != 1 || !repository.checkpointed || !repository.released {
		t.Fatalf("calls=%d checkpointed=%t released=%t", ingestion.calls, repository.checkpointed, repository.released)
	}
}

type batchRepository struct {
	Repository
	failErr error
}

func (r batchRepository) CompleteChunk(context.Context, chunk) error    { return nil }
func (r batchRepository) FailChunk(context.Context, chunk, error) error { return r.failErr }

type batchIngestion struct{ ContractIngestion }

func (batchIngestion) FetchAndSaveContractsPage(ctx context.Context, _, _ time.Time, cursor int64) (syncpipeline.SyncPageResult, error) {
	if cursor == 1 {
		return syncpipeline.SyncPageResult{}, errors.New("fetch failed")
	}
	return syncpipeline.SyncPageResult{Done: true}, ctx.Err()
}

func TestProcessClaimedChunksFinishesBatchAndReturnsPersistenceError(t *testing.T) {
	t.Parallel()
	persistErr := errors.New("persist failure failed")
	for _, failErr := range []error{nil, persistErr} {
		s := &Service{logger: slog.New(slog.DiscardHandler), cfgRepo: batchConfig{}, repository: batchRepository{failErr: failErr}, ingestion: batchIngestion{}}
		processed, err := s.processClaimedChunks(t.Context(), []chunk{{ID: 1, CursorAfter: 1}, {ID: 2}})
		if processed != 1 || !errors.Is(err, failErr) {
			t.Fatalf("processed=%d error=%v, want 1 and %v", processed, err, failErr)
		}
	}
}

func TestTenderObservationsPreserveSourceFreshnessAndLegacyIDs(t *testing.T) {
	t.Parallel()
	observedAt := time.Date(2026, 9, 4, 0, 0, 0, 0, time.UTC)
	got := tenderObservations(syncpipeline.SyncPageResult{
		TrdBuyIDs:          []int64{1},
		TenderObservations: []syncpipeline.TenderObservation{{TrdBuyID: 2, ObservedAt: observedAt}},
	})
	if len(got) != 2 || got[0].TrdBuyID != 2 || !got[0].ObservedAt.Equal(observedAt) ||
		got[1].TrdBuyID != 1 || !got[1].ObservedAt.IsZero() {
		t.Fatalf("source observations = %+v", got)
	}
	legacy := tenderObservations(syncpipeline.SyncPageResult{TrdBuyIDs: []int64{3}})
	if len(legacy) != 1 || legacy[0].TrdBuyID != 3 || !legacy[0].ObservedAt.IsZero() {
		t.Fatalf("legacy observations = %+v", legacy)
	}
}

func TestProcessArchivalContractTaskPagesStopsAfterLimit(t *testing.T) {
	t.Parallel()

	callCount := 0
	fetch := func(_ context.Context, _ int, cursorAfter int64) (syncpipeline.SyncPageResult, error) {
		callCount++
		if cursorAfter == 0 {
			return syncpipeline.SyncPageResult{
				Done:       false,
				NextCursor: 11,
				Synced:     2,
				TrdBuyIDs:  []int64{123, 456},
			}, nil
		}

		return syncpipeline.SyncPageResult{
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
		archivalTask{ID: 1, FinYear: 2020},
		1,
		fetch,
		func(_ context.Context, _ []syncpipeline.TenderObservation) error { return nil },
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
	fetch := func(_ context.Context, _ int, cursorAfter int64) (syncpipeline.SyncPageResult, error) {
		callCount++
		switch callCount {
		case 1:
			return syncpipeline.SyncPageResult{
				Done:       false,
				NextCursor: cursorAfter + 10,
				Synced:     2,
				TrdBuyIDs:  []int64{1},
			}, nil
		case 2:
			return syncpipeline.SyncPageResult{
				Done:       false,
				NextCursor: cursorAfter + 20,
				Synced:     3,
				TrdBuyIDs:  []int64{2},
			}, nil
		default:
			t.Fatalf("unexpected fetch call %d", callCount)
			return syncpipeline.SyncPageResult{}, nil
		}
	}

	checkpointCalls := 0
	releaseCalls := 0
	completeCalls := 0
	pages, err := processArchivalContractTaskPages(
		context.Background(),
		archivalTask{ID: 4, FinYear: 2023},
		2,
		fetch,
		func(_ context.Context, _ []syncpipeline.TenderObservation) error { return nil },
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
	fetch := func(_ context.Context, _ int, _ int64) (syncpipeline.SyncPageResult, error) {
		callCount++
		if callCount == 1 {
			return syncpipeline.SyncPageResult{
				Done:       false,
				NextCursor: 11,
				Synced:     2,
				TrdBuyIDs:  []int64{123},
			}, nil
		}
		return syncpipeline.SyncPageResult{
			Done:      true,
			Synced:    3,
			TrdBuyIDs: []int64{456},
		}, nil
	}

	pages, err := processArchivalContractTaskPages(
		context.Background(),
		archivalTask{ID: 2, FinYear: 2021, CursorAfter: 5},
		2,
		fetch,
		func(_ context.Context, observations []syncpipeline.TenderObservation) error {
			enqueueCalls++
			if len(observations) != 0 && observations[0].TrdBuyID == 123 {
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
	fetch := func(_ context.Context, _ int, _ int64) (syncpipeline.SyncPageResult, error) {
		callCount++
		if callCount == 1 {
			return syncpipeline.SyncPageResult{
				Done:       false,
				NextCursor: 11,
				Synced:     2,
				TrdBuyIDs:  []int64{1},
			}, nil
		}
		return syncpipeline.SyncPageResult{}, fetchErr
	}

	checkpointCalls := 0
	_, err := processArchivalContractTaskPages(
		context.Background(),
		archivalTask{ID: 3, FinYear: 2022},
		5,
		fetch,
		func(_ context.Context, _ []syncpipeline.TenderObservation) error { return nil },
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
