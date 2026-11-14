package syncing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
)

type configStub struct{ chunkDays int }

func (c configStub) GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error) {
	return serviceconfig.BusinessConfig{ContractSyncChunkDays: c.chunkDays}, nil
}

type watermarkStub struct {
	last    time.Time
	updated []time.Time
}

func (w *watermarkStub) GetLastSyncTime(context.Context, string) (time.Time, error) {
	return w.last, nil
}

func (w *watermarkStub) UpdateLastSyncTime(_ context.Context, _ string, at time.Time) error {
	w.updated = append(w.updated, at)
	return nil
}

type pageRequest struct {
	from, to time.Time
	after    int64
}

// sourceStub serves pages of 2 contracts with consecutive cursors. A chunk is
// exhausted after pagesPerChunk pages.
type sourceStub struct {
	pagesPerChunk int
	requests      []pageRequest
	failAt        int
	archival      map[int][]int64
}

func (s *sourceStub) FetchAndSaveContractsPage(
	_ context.Context, from, to time.Time, after int64,
) (syncpipeline.SyncPageResult, error) {
	s.requests = append(s.requests, pageRequest{from, to, after})
	if s.failAt == len(s.requests) {
		return syncpipeline.SyncPageResult{}, errors.New("source down")
	}
	if after >= int64(s.pagesPerChunk*10) {
		return syncpipeline.SyncPageResult{Done: true}, nil
	}
	return syncpipeline.SyncPageResult{NextCursor: after + 10, Synced: 2, TrdBuyIDs: []int64{after + 1}}, nil
}

func (s *sourceStub) FetchAndSaveArchivalContractsPage(
	_ context.Context, year int, after int64,
) (syncpipeline.SyncPageResult, error) {
	pages := s.archival[year]
	for _, cursor := range pages {
		if cursor > after {
			return syncpipeline.SyncPageResult{NextCursor: cursor, Synced: 1}, nil
		}
	}
	return syncpipeline.SyncPageResult{Done: true}, nil
}

func (s *sourceStub) FetchAndSaveTenderParticipantsByTrdBuyID(context.Context, int64) error {
	return nil
}

type archivalStub struct {
	cursor    map[int]int64
	completed map[int]bool
}

func (a *archivalStub) EnsureArchivalYears(context.Context, int, int) error { return nil }
func (a *archivalStub) IncompleteArchivalYears(context.Context) ([]int, error) {
	return nil, nil
}

func (a *archivalStub) ArchivalCursor(_ context.Context, year int) (int64, bool, error) {
	return a.cursor[year], a.completed[year], nil
}

func (a *archivalStub) SaveArchivalCursor(_ context.Context, year int, cursor int64, _ int) error {
	a.cursor[year] = cursor
	return nil
}

func (a *archivalStub) CompleteArchivalYear(_ context.Context, year int) error {
	a.completed[year] = true
	return nil
}

func day(d int) time.Time { return time.Date(2026, time.October, d, 0, 0, 0, 0, time.UTC) }

func TestPlanWindowOverlapsThePreviousWindowByThreeDays(t *testing.T) {
	t.Parallel()

	service := NewService(slog.New(slog.DiscardHandler), configStub{}, &watermarkStub{last: day(10)}, nil, nil)
	window, err := service.PlanWindow(t.Context(), time.Date(2026, time.October, 12, 15, 30, 0, 0, time.UTC))

	require.NoError(t, err)
	assert.Equal(t, Window{From: day(7), To: day(12), ChunkFrom: day(7)}, window)
}

func TestSyncWindowFetchesEveryChunkAndAdvancesTheWatermarkLast(t *testing.T) {
	t.Parallel()

	source := &sourceStub{pagesPerChunk: 2}
	watermark := &watermarkStub{}
	service := NewService(slog.New(slog.DiscardHandler), configStub{chunkDays: 2}, watermark, nil, source)
	var (
		observed    []int64
		checkpoints []Window
	)
	err := service.SyncWindow(t.Context(), Window{From: day(1), To: day(3), ChunkFrom: day(1)},
		func(_ context.Context, tenders []syncpipeline.TenderObservation) error {
			for _, tender := range tenders {
				observed = append(observed, tender.TrdBuyID)
			}
			return nil
		},
		func(_ context.Context, window Window) error {
			// The watermark moves only after every page is stored.
			assert.Empty(t, watermark.updated)
			checkpoints = append(checkpoints, window)
			return nil
		})

	require.NoError(t, err)
	assert.Equal(t, []pageRequest{
		{day(1), day(2), 0}, {day(1), day(2), 10}, {day(1), day(2), 20},
		{day(3), day(3), 0}, {day(3), day(3), 10}, {day(3), day(3), 20},
	}, source.requests)
	assert.Equal(t, []int64{1, 11, 1, 11}, observed)
	assert.Equal(t, Window{From: day(1), To: day(3), ChunkFrom: day(4), Synced: 8}, checkpoints[len(checkpoints)-1])
	assert.Equal(t, []time.Time{day(3)}, watermark.updated)
}

func TestSyncWindowResumesAfterTheLastStoredPage(t *testing.T) {
	t.Parallel()

	source := &sourceStub{pagesPerChunk: 2}
	service := NewService(slog.New(slog.DiscardHandler), configStub{chunkDays: 5}, &watermarkStub{}, nil, source)
	resumed := Window{From: day(1), To: day(2), ChunkFrom: day(1), After: 10, Synced: 2}

	require.NoError(t, service.SyncWindow(t.Context(), resumed,
		func(context.Context, []syncpipeline.TenderObservation) error { return nil },
		func(context.Context, Window) error { return nil }))
	assert.Equal(t, pageRequest{day(1), day(2), 10}, source.requests[0])
}

func TestSyncWindowKeepsTheWatermarkWhenAPageFails(t *testing.T) {
	t.Parallel()

	source := &sourceStub{pagesPerChunk: 2, failAt: 2}
	watermark := &watermarkStub{}
	service := NewService(slog.New(slog.DiscardHandler), configStub{chunkDays: 1}, watermark, nil, source)
	var saved []Window

	err := service.SyncWindow(t.Context(), Window{From: day(1), To: day(1), ChunkFrom: day(1)},
		func(context.Context, []syncpipeline.TenderObservation) error { return nil },
		func(_ context.Context, window Window) error {
			saved = append(saved, window)
			return nil
		})

	require.ErrorContains(t, err, "source down")
	assert.Empty(t, watermark.updated)
	assert.Equal(t, []Window{{From: day(1), To: day(1), ChunkFrom: day(1), After: 10, Synced: 2}}, saved)
}

func TestSyncArchivalYearSavesEveryPageAndCompletesTheYear(t *testing.T) {
	t.Parallel()

	source := &sourceStub{archival: map[int][]int64{2019: {5, 9}}}
	archival := &archivalStub{cursor: map[int]int64{}, completed: map[int]bool{}}
	service := NewService(slog.New(slog.DiscardHandler), configStub{}, &watermarkStub{}, archival, source)

	done, err := service.SyncArchivalYear(t.Context(), 2019, time.Minute,
		func(context.Context, []syncpipeline.TenderObservation) error { return nil })

	require.NoError(t, err)
	assert.True(t, done)
	assert.Equal(t, int64(9), archival.cursor[2019])
	assert.True(t, archival.completed[2019])
}

func TestSyncArchivalYearStopsWhenTheBudgetIsSpent(t *testing.T) {
	t.Parallel()

	source := &sourceStub{archival: map[int][]int64{2019: {5, 9}}}
	archival := &archivalStub{cursor: map[int]int64{}, completed: map[int]bool{}}
	service := NewService(slog.New(slog.DiscardHandler), configStub{}, &watermarkStub{}, archival, source)

	done, err := service.SyncArchivalYear(t.Context(), 2019, 0,
		func(context.Context, []syncpipeline.TenderObservation) error { return nil })

	require.NoError(t, err)
	assert.False(t, done)
	assert.False(t, archival.completed[2019])
}

func TestSyncArchivalYearSkipsACompletedYear(t *testing.T) {
	t.Parallel()

	source := &sourceStub{}
	archival := &archivalStub{cursor: map[int]int64{}, completed: map[int]bool{2019: true}}
	service := NewService(slog.New(slog.DiscardHandler), configStub{}, &watermarkStub{}, archival, source)

	done, err := service.SyncArchivalYear(t.Context(), 2019, time.Minute,
		func(context.Context, []syncpipeline.TenderObservation) error { return nil })

	require.NoError(t, err)
	assert.True(t, done)
}

func TestTenderObservationsPreserveSourceFreshnessAndLegacyIDs(t *testing.T) {
	t.Parallel()

	observedAt := time.Date(2026, 9, 4, 0, 0, 0, 0, time.UTC)
	got := tenderObservations(syncpipeline.SyncPageResult{
		TrdBuyIDs:          []int64{1, 2},
		TenderObservations: []syncpipeline.TenderObservation{{TrdBuyID: 2, ObservedAt: observedAt}},
	})

	assert.Equal(t, []syncpipeline.TenderObservation{{TrdBuyID: 2, ObservedAt: observedAt}, {TrdBuyID: 1}}, got)
}

func TestIsProcurementUnavailableNeedsAClassifiedSourceFailure(t *testing.T) {
	t.Parallel()

	// Unclassified errors are retried, but they come from our side, so they
	// are not a source outage.
	assert.False(t, IsProcurementUnavailable(errors.New("insert contracts")))
	assert.True(t, IsProcurementUnavailable(
		fmt.Errorf("fetch batch: %w", NewProcurementError(errors.New("unexpected HTTP status 500"), true, 0, false))))
	assert.False(t, IsProcurementUnavailable(NewProcurementError(errors.New("token expired"), true, 0, true)))
}
