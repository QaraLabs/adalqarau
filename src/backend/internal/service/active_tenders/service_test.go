package activetenders

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/active_tenders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	serviceconfigmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

type testConfig map[string]string

func (c testConfig) GetByKey(_ context.Context, key string) (*serviceconfigmodel.ServiceConfig, error) {
	value, ok := c[key]
	if !ok {
		return nil, fmt.Errorf("missing %s", key)
	}
	return &serviceconfigmodel.ServiceConfig{Key: key, Value: value}, nil
}

type testRepository struct {
	list       []model.Tender
	saved      []model.Tender
	regionIDs  []int32
	allRegions bool
}

func (r *testRepository) List(_ context.Context, _ int64, _, _ int32, regionIDs []int32, allRegions bool) ([]model.Tender, error) {
	r.regionIDs, r.allRegions = regionIDs, allRegions
	return r.list, nil
}
func (r *testRepository) ReplaceWindow(_ context.Context, _ time.Time, rows []model.Tender) error {
	r.saved = rows
	return nil
}

type testMarker struct{}

func (testMarker) BumpIngestionGeneration(context.Context) error { return nil }

type testSource struct{ calls []int64 }

func (s *testSource) FetchActiveTendersPage(_ context.Context, _, _ time.Time, after int64) (model.Page, error) {
	s.calls = append(s.calls, after)
	if after != 0 {
		return model.Page{Tenders: []model.Tender{{ID: 201}}, NextAfter: 201}, nil
	}
	rows := make([]model.Tender, 200)
	for i := range rows {
		rows[i].ID = int64(i + 1)
	}
	return model.Page{Tenders: rows, NextAfter: 200, HasMore: true}, nil
}

func TestListUsesKeysetPagination(t *testing.T) {
	repo := &testRepository{list: []model.Tender{{ID: 10}, {ID: 20}, {ID: 30}}}
	service := NewService(repo, testConfig{"active_tenders_history_days": "365"}, testMarker{})
	rows, next, err := service.List(t.Context(), region.Regions{region.Astana}, 0, 2)
	if err != nil || len(rows) != 2 || next == nil || *next != 20 {
		t.Fatalf("List() = (%v, %v, %v)", rows, next, err)
	}
	if repo.allRegions || len(repo.regionIDs) != 1 || repo.regionIDs[0] != int32(region.Astana) {
		t.Fatalf("region filter = (%v, %t)", repo.regionIDs, repo.allRegions)
	}
}

func TestSyncAdvancesOWSCursorAndReconcilesOnce(t *testing.T) {
	repo := &testRepository{}
	source := &testSource{}
	service := NewService(repo, testConfig{
		"active_tenders_sync_lookback_days": "365",
		"active_tenders_sync_max_pages":     "3",
	}, testMarker{})
	count, err := service.Sync(t.Context(), source, time.Now())
	if err != nil || count != 201 || len(repo.saved) != 201 {
		t.Fatalf("Sync() = (%d, %v), saved=%d", count, err, len(repo.saved))
	}
	if len(source.calls) != 2 || source.calls[0] != 0 || source.calls[1] != 200 {
		t.Fatalf("OWS cursors = %v", source.calls)
	}
}

// Filtered-out raw records still consume pages. An incomplete scan must not
// publish collected rows or replace the previously valid snapshot.
func TestSyncIncompleteScanPreservesSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name      string
		failAt    int64
		wantError string
		wantCalls int
	}{
		{"10000 closed records before one active", -1, "page limit", 50},
		{"upstream failure after a collected tender", 200, "upstream unavailable", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &testRepository{saved: []model.Tender{{ID: 42}}}
			source := &boundedScanSource{failAt: tc.failAt}
			service := NewService(repo, testConfig{
				"active_tenders_sync_lookback_days": "365",
				"active_tenders_sync_max_pages":     "50",
			}, testMarker{})
			count, err := service.Sync(t.Context(), source, time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC))
			if err == nil || !strings.Contains(err.Error(), tc.wantError) || count != 0 {
				t.Fatalf("Sync() = (%d, %v)", count, err)
			}
			if len(repo.saved) != 1 || repo.saved[0].ID != 42 {
				t.Fatalf("incomplete scan replaced snapshot: %v", repo.saved)
			}
			if source.calls != tc.wantCalls {
				t.Fatalf("calls = %d, want %d", source.calls, tc.wantCalls)
			}
		})
	}
}

type boundedScanSource struct {
	calls  int
	failAt int64
}

func (s *boundedScanSource) FetchActiveTendersPage(_ context.Context, _, _ time.Time, after int64) (model.Page, error) {
	if after != int64(s.calls)*200 {
		return model.Page{}, fmt.Errorf("raw cursor = %d, want %d", after, s.calls*200)
	}
	s.calls++
	if after == s.failAt {
		return model.Page{}, errors.New("upstream unavailable")
	}
	if after == 10000 {
		return model.Page{Tenders: []model.Tender{{ID: 10001}}, NextAfter: 10001}, nil
	}
	page := model.Page{HasMore: true, NextAfter: after + 200}
	if s.failAt >= 0 {
		page.Tenders = []model.Tender{{ID: after + 1}}
	}
	return page, nil
}

func TestSyncFindsActiveTenderAfterClosedPages(t *testing.T) {
	repo := &testRepository{}
	source := &boundedScanSource{failAt: -1}
	service := NewService(repo, testConfig{
		"active_tenders_sync_lookback_days": "365",
		// A nonpositive value uses the default budget, which must cover >50 pages.
		"active_tenders_sync_max_pages": "0",
	}, testMarker{})
	count, err := service.Sync(t.Context(), source, time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC))
	if err != nil || count != 1 || len(repo.saved) != 1 || repo.saved[0].ID != 10001 || source.calls != 51 {
		t.Fatalf("Sync() = (%d, %v), saved=%v, calls=%d", count, err, repo.saved, source.calls)
	}
}

type cursorSource struct {
	cursors []int64
	calls   int
}

func (s *cursorSource) FetchActiveTendersPage(_ context.Context, _, _ time.Time, after int64) (model.Page, error) {
	if s.calls > 0 && after != s.cursors[s.calls-1] {
		return model.Page{}, fmt.Errorf("cursor = %d, want %d", after, s.cursors[s.calls-1])
	}
	if s.calls == len(s.cursors) {
		return model.Page{Tenders: []model.Tender{{ID: 1}}}, nil
	}
	next := s.cursors[s.calls]
	s.calls++
	return model.Page{NextAfter: next, HasMore: true}, nil
}

func TestSyncCursorOrderingAndLoops(t *testing.T) {
	// The measured status-filtered source takes 80 pages, with descending IDs.
	productionCursors := make([]int64, 79)
	for i := range productionCursors {
		productionCursors[i] = int64(16000 - i*200)
	}
	for _, tc := range []struct {
		name    string
		cursors []int64
		wantErr bool
	}{
		{"descending raw IDs", []int64{900, 700, 500}, false},
		{"80 pages fit the default budget", productionCursors, false},
		{"repeated page", []int64{900, 900}, true},
		{"cursor cycle", []int64{900, 700, 900}, true},
		{"zero cursor", []int64{0}, true},
		{"negative cursor", []int64{-1}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &testRepository{saved: []model.Tender{{ID: 42}}}
			service := NewService(repo, testConfig{
				"active_tenders_sync_lookback_days": "365",
				"active_tenders_sync_max_pages":     "0",
			}, testMarker{})
			count, err := service.Sync(t.Context(), &cursorSource{cursors: tc.cursors}, time.Now())
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), "cursor did not advance") || count != 0 || repo.saved[0].ID != 42 {
					t.Fatalf("incomplete scan: count=%d, err=%v, saved=%v", count, err, repo.saved)
				}
			} else if err != nil || count != 1 || len(repo.saved) != 1 || repo.saved[0].ID != 1 {
				t.Fatalf("complete scan: count=%d, err=%v, saved=%v", count, err, repo.saved)
			}
		})
	}
}
