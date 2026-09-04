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
}

func (q *listQueries) ListActiveTenders(context.Context, db.ListActiveTendersParams) ([]db.ListActiveTendersRow, error) {
	now := pgtype.Timestamptz{Time: time.Now(), Valid: true}
	return []db.ListActiveTendersRow{{ID: 1, PublishedAt: now, ApplicationDeadline: now}}, nil
}

func (q *listQueries) ListActiveTenderItems(_ context.Context, params db.ListActiveTenderItemsParams) ([]db.ListActiveTenderItemsRow, error) {
	q.itemParams = params
	return nil, nil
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
