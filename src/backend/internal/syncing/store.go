package syncing

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

// Store keeps how far the archival backfill of each financial year reached.
type Store struct {
	queries Queries
}

func NewStore(queries Queries) *Store {
	return &Store{queries: queries}
}

func (r *Store) EnsureArchivalYears(ctx context.Context, startYear, endYear int) error {
	if startYear > endYear {
		return nil
	}
	if err := r.queries.EnsureArchivalContractSyncYears(ctx, db.EnsureArchivalContractSyncYearsParams{
		StartYear: int32(startYear),
		EndYear:   int32(endYear),
	}); err != nil {
		return fmt.Errorf("ensure archival years: %w", err)
	}
	return nil
}

func (r *Store) IncompleteArchivalYears(ctx context.Context) ([]int, error) {
	rows, err := r.queries.ListIncompleteArchivalContractSyncYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("list incomplete archival years: %w", err)
	}
	years := make([]int, len(rows))
	for i, year := range rows {
		years[i] = int(year)
	}
	return years, nil
}

func (r *Store) ArchivalCursor(ctx context.Context, finYear int) (int64, bool, error) {
	row, err := r.queries.GetArchivalContractSyncProgress(ctx, int32(finYear))
	if err != nil {
		return 0, false, fmt.Errorf("get archival progress of %d: %w", finYear, err)
	}
	return row.CursorAfter, row.CompletedAt.Valid, nil
}

func (r *Store) SaveArchivalCursor(ctx context.Context, finYear int, cursor int64, synced int) error {
	if err := r.queries.SaveArchivalContractSyncProgress(ctx, db.SaveArchivalContractSyncProgressParams{
		FinYear:         int32(finYear),
		CursorAfter:     cursor,
		ContractsSynced: int64(synced),
	}); err != nil {
		return fmt.Errorf("save archival progress of %d: %w", finYear, err)
	}
	return nil
}

func (r *Store) CompleteArchivalYear(ctx context.Context, finYear int) error {
	if err := r.queries.CompleteArchivalContractSyncYear(ctx, int32(finYear)); err != nil {
		return fmt.Errorf("complete archival year %d: %w", finYear, err)
	}
	return nil
}
