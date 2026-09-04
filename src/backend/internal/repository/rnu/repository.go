package rnu

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	UpsertRNUEntry(context.Context, db.UpsertRNUEntryParams) error
	ReconcileRNUEntries(context.Context, []string) (int64, error)
	CountRNUEntries(context.Context) (int64, error)
	ListCompanyRNUEntries(context.Context, db.ListCompanyRNUEntriesParams) ([]db.ListCompanyRNUEntriesRow, error)
}

func (r *Repository) Count(ctx context.Context) (int64, error) {
	count, err := r.queries.CountRNUEntries(ctx)
	if err != nil {
		return 0, fmt.Errorf("count RNU entries: %w", err)
	}
	return count, nil
}

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

type Repository struct {
	txSource     TxSource
	queries      Queries
	queriesForTx func(pgx.Tx) Queries
}

func NewRepository(txSource TxSource, queries Queries, queriesForTx func(pgx.Tx) Queries) *Repository {
	return &Repository{txSource: txSource, queries: queries, queriesForTx: queriesForTx}
}

func (r *Repository) ReplaceAll(ctx context.Context, entries []rnu.Entry) (int64, error) {
	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin RNU reconciliation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	queries := r.queriesForTx(tx)
	seen := make([]string, 0, len(entries))
	for _, entry := range entries {
		seen = append(seen, entry.SourceEntryID)
		err = queries.UpsertRNUEntry(ctx, db.UpsertRNUEntryParams{
			SourceEntryID: entry.SourceEntryID, RnuID: entry.RNUID,
			SupplierBin: entry.SupplierBIN, SupplierNameRu: entry.SupplierNameRu,
			SupplierNameKk: entry.SupplierNameKk, ReasonID: entry.ReasonID,
			SourceSystemID: entry.SourceSystemID, StartDate: timestamp(entry.StartDate),
			EndDate: timestamp(entry.EndDate), IndexDate: timestamp(entry.IndexDate),
		})
		if err != nil {
			return 0, fmt.Errorf("upsert RNU entry %q: %w", entry.SourceEntryID, err)
		}
	}
	deleted, err := queries.ReconcileRNUEntries(ctx, seen)
	if err != nil {
		return 0, fmt.Errorf("reconcile RNU entries: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit RNU reconciliation: %w", err)
	}
	return deleted, nil
}

func (r *Repository) ListCompany(ctx context.Context, bin string, regionIDs []int32, hasAllRegions bool) ([]rnu.Entry, error) {
	rows, err := r.queries.ListCompanyRNUEntries(ctx, db.ListCompanyRNUEntriesParams{
		SupplierBin: bin, HasAllRegions: hasAllRegions, RegionIds: regionIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("list company RNU entries: %w", err)
	}
	result := make([]rnu.Entry, 0, len(rows))
	for _, row := range rows {
		result = append(result, rnu.Entry{
			SourceEntryID: row.SourceEntryID, RNUID: row.RnuID, SupplierBIN: row.SupplierBin,
			SupplierNameRu: row.SupplierNameRu, SupplierNameKk: row.SupplierNameKk,
			ReasonID: row.ReasonID, SourceSystemID: row.SourceSystemID,
			StartDate: timePointer(row.StartDate), EndDate: timePointer(row.EndDate),
			IndexDate: timePointer(row.IndexDate),
		})
	}
	return result, nil
}

func timestamp(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *value, Valid: true}
}

func timePointer(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}
