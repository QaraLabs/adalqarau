package activetenders

import (
	"context"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type listQueries struct {
	itemParams db.ListActiveTenderItemsParams
	items      []db.ListActiveTenderItemsRow
}

func (q *listQueries) ListActiveTenders(context.Context, db.ListActiveTendersParams) ([]db.ListActiveTendersRow, error) {
	now := pgtype.Timestamptz{Time: time.Now(), Valid: true}
	return []db.ListActiveTendersRow{{ID: 1, PublishedAt: now, ApplicationDeadline: now}}, nil
}

func (q *listQueries) ListActiveTenderItems(_ context.Context, params db.ListActiveTenderItemsParams) ([]db.ListActiveTenderItemsRow, error) {
	q.itemParams = params
	return q.items, nil
}

func (*listQueries) UpsertActiveTender(context.Context, db.UpsertActiveTenderParams) error {
	return nil
}
func (*listQueries) DeleteActiveTenderItems(context.Context, int64) error { return nil }
func (*listQueries) InsertActiveTenderItem(context.Context, db.InsertActiveTenderItemParams) error {
	return nil
}
func (*listQueries) ReconcileActiveTenders(context.Context, db.ReconcileActiveTendersParams) error {
	return nil
}

func TestListScopesHistoricalPricesToAuthenticatedRegions(t *testing.T) {
	queries := &listQueries{}
	repository := NewRepository(nil, queries, nil)
	if _, err := repository.List(t.Context(), 0, 25, 365, []int32{7}, false); err != nil {
		t.Fatal(err)
	}
	if queries.itemParams.AllRegions || len(queries.itemParams.RegionIds) != 1 || queries.itemParams.RegionIds[0] != 7 {
		t.Fatalf("historical price region filter = (%v, %t)", queries.itemParams.RegionIds, queries.itemParams.AllRegions)
	}
}

func TestListRetainsLotIdentity(t *testing.T) {
	queries := &listQueries{items: []db.ListActiveTenderItemsRow{
		{ID: 99, TenderID: 1, NameRu: "Plan"},
		{ID: 99, LotID: 99, TenderID: 1, NameRu: "Lot", Quantity: 3, Amount: 45},
	}}
	rows, err := NewRepository(nil, queries, nil).List(t.Context(), 0, 25, 365, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	items := rows[0].Items
	if len(items) != 2 || items[0].LotID != 0 || items[1].LotID != 99 || items[1].Quantity != 3 || items[1].Amount != 45 || items[1].HistoricalAveragePrice != nil {
		t.Fatalf("lot identity or published values changed: %+v", items)
	}
}
