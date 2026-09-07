package activetenders

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/active_tenders"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	ListActiveTenders(context.Context, db.ListActiveTendersParams) ([]db.ListActiveTendersRow, error)
	ListActiveTenderItems(context.Context, db.ListActiveTenderItemsParams) ([]db.ListActiveTenderItemsRow, error)
	UpsertActiveTender(context.Context, db.UpsertActiveTenderParams) error
	DeleteActiveTenderItems(context.Context, int64) error
	InsertActiveTenderItem(context.Context, db.InsertActiveTenderItemParams) error
	ReconcileActiveTenders(context.Context, db.ReconcileActiveTendersParams) error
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

func (r *Repository) List(
	ctx context.Context,
	after int64,
	limit, historyDays int32,
	regionIDs []int32,
	allRegions bool,
) ([]model.Tender, error) {
	rows, err := r.queries.ListActiveTenders(ctx, db.ListActiveTendersParams{
		AfterID: after, AllRegions: allRegions, RegionIds: regionIDs, PageSize: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list active tenders: %w", err)
	}
	tenders := make([]model.Tender, len(rows))
	ids := make([]int64, len(rows))
	byID := make(map[int64]int, len(rows))
	for idx, row := range rows {
		tenders[idx] = model.Tender{
			ID: row.ID, Number: row.Number, NameRu: row.NameRu, NameKk: row.NameKk,
			CustomerBin: row.CustomerBin, CustomerNameRu: row.CustomerNameRu,
			CustomerNameKk: row.CustomerNameKk, CustomerRegion: row.CustomerRegionID,
			PublishedAt: row.PublishedAt.Time,
			Deadline:    row.ApplicationDeadline.Time, StatusID: row.StatusID,
			StatusRu: row.StatusRu, StatusKk: row.StatusKk, TotalSum: row.TotalSum,
		}
		ids[idx], byID[row.ID] = row.ID, idx
	}
	if len(ids) == 0 {
		return tenders, nil
	}
	items, err := r.queries.ListActiveTenderItems(ctx, db.ListActiveTenderItemsParams{
		HistoryDays: historyDays, AllRegions: allRegions, RegionIds: regionIDs, TenderIds: ids,
	})
	if err != nil {
		return nil, fmt.Errorf("list active tender items: %w", err)
	}
	for _, row := range items {
		item := model.Item{ID: row.ID, LotID: row.LotID, TenderID: row.TenderID, NameRu: row.NameRu, NameKk: row.NameKk, EnstruCode: row.EnstruCode, UnitCode: row.UnitCode, Quantity: row.Quantity, Amount: row.Amount}
		if row.HasHistoricalAveragePrice {
			value := row.HistoricalAveragePrice
			item.HistoricalAveragePrice = &value
		}
		idx := byID[row.TenderID]
		tenders[idx].Items = append(tenders[idx].Items, item)
	}
	return tenders, nil
}

func (r *Repository) ReplaceWindow(ctx context.Context, windowStart time.Time, tenders []model.Tender) error {
	tx, err := r.txSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin active tender reconciliation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	queries := r.queriesForTx(tx)
	seen := make([]int64, 0, len(tenders))
	for _, tender := range tenders {
		seen = append(seen, tender.ID)
		err = queries.UpsertActiveTender(ctx, db.UpsertActiveTenderParams{
			ID: tender.ID, Number: tender.Number, NameRu: tender.NameRu, NameKk: tender.NameKk,
			CustomerBin: tender.CustomerBin, CustomerNameRu: tender.CustomerNameRu,
			CustomerNameKk: tender.CustomerNameKk, CustomerRegionID: tender.CustomerRegion,
			PublishedAt:         timestamp(tender.PublishedAt),
			ApplicationDeadline: timestamp(tender.Deadline), StatusID: tender.StatusID,
			StatusRu: tender.StatusRu, StatusKk: tender.StatusKk, TotalSum: tender.TotalSum,
		})
		if err != nil {
			return fmt.Errorf("upsert active tender %d: %w", tender.ID, err)
		}
		if err = queries.DeleteActiveTenderItems(ctx, tender.ID); err != nil {
			return fmt.Errorf("replace tender %d items: %w", tender.ID, err)
		}
		for _, item := range tender.Items {
			err = queries.InsertActiveTenderItem(ctx, db.InsertActiveTenderItemParams{ID: item.ID, LotID: item.LotID, TenderID: tender.ID, NameRu: item.NameRu, NameKk: item.NameKk, EnstruCode: item.EnstruCode, UnitCode: item.UnitCode, Quantity: item.Quantity, Amount: item.Amount})
			if err != nil {
				return fmt.Errorf("insert active tender item %d: %w", item.ID, err)
			}
		}
	}
	if err = queries.ReconcileActiveTenders(ctx, db.ReconcileActiveTendersParams{WindowStart: timestamp(windowStart), SeenIds: seen}); err != nil {
		return fmt.Errorf("reconcile removed active tenders: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit active tender reconciliation: %w", err)
	}
	return nil
}

func timestamp(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}
