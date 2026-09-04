package activetenders

import (
	"context"
	"fmt"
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
	service := NewService(repo, testConfig{"active_tenders_history_days": "365"})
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
	})
	count, err := service.Sync(t.Context(), source, time.Now())
	if err != nil || count != 201 || len(repo.saved) != 201 {
		t.Fatalf("Sync() = (%d, %v), saved=%d", count, err, len(repo.saved))
	}
	if len(source.calls) != 2 || source.calls[0] != 0 || source.calls[1] != 200 {
		t.Fatalf("OWS cursors = %v", source.calls)
	}
}
