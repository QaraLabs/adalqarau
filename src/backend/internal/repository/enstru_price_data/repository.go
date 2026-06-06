package enstru_price_data

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}

func (r *Repository) GetDistinctEnstruCodes(
	ctx context.Context,
	limit, offset int,
) ([]enstru_price_data.EnstruWithUnit, error) {
	const op = "enstru_price_data.Repository.GetDistinctEnstruCodes"

	rows, err := r.queries.ListDistinctEnstruCodes(ctx, db.ListDistinctEnstruCodesParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("%s: query distinct enstru codes: %w", op, err)
	}

	return lo.Map(
		rows,
		func(row db.ListDistinctEnstruCodesRow, _ int) enstru_price_data.EnstruWithUnit {
			return enstru_price_data.EnstruWithUnit{
				RefEnstruCode: lo.FromPtr(row.RefEnstruCode),
				RefUnitsCode:  lo.FromPtr(row.RefUnitsCode),
			}
		},
	), nil
}

func (r *Repository) GetExistingYears(ctx context.Context, enstru, unit string) ([]int, error) {
	const op = "enstru_price_data.Repository.GetExistingYears"

	years, err := r.queries.ListExistingEnstruYears(ctx, db.ListExistingEnstruYearsParams{
		RefEnstruCode: enstru,
		RefUnitsCode:  unit,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: query existing years: %w", op, err)
	}

	return lo.Map(years, func(year int32, _ int) int { return int(year) }), nil
}

func (r *Repository) GetDistinctUnitsForEnstru(
	ctx context.Context,
	enstruCode string,
) ([]string, error) {
	const op = "enstru_price_data.Repository.GetDistinctUnitsForEnstru"

	units, err := r.queries.ListDistinctUnitsForEnstru(ctx, &enstruCode)
	if err != nil {
		return nil, fmt.Errorf("%s: query distinct units: %w", op, err)
	}

	return lo.Map(units, func(unit *string, _ int) string { return lo.FromPtr(unit) }), nil
}

func (r *Repository) HasPriceData(
	ctx context.Context,
	enstru, unit string,
	year int,
) (bool, error) {
	const op = "enstru_price_data.Repository.HasPriceData"

	exists, err := r.queries.HasPriceData(ctx, db.HasPriceDataParams{
		RefEnstruCode: enstru,
		RefUnitsCode:  unit,
		Year:          int32(year),
	})
	if err != nil {
		return false, fmt.Errorf("%s: check existence: %w", op, err)
	}

	return exists, nil
}

func (r *Repository) GetContractPlansBatch(ctx context.Context, lastID int64, limit int) ([]struct {
	ID            int64
	RefEnstruCode string
	RefUnitsCode  string
}, error) {
	rows, err := r.queries.ListContractPlansBatch(ctx, db.ListContractPlansBatchParams{
		ID:    lastID,
		Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("query contract plans batch: %w", err)
	}

	results := make([]struct {
		ID            int64
		RefEnstruCode string
		RefUnitsCode  string
	}, 0, len(rows))

	for _, row := range rows {
		results = append(results, struct {
			ID            int64
			RefEnstruCode string
			RefUnitsCode  string
		}{
			ID:            row.ID,
			RefEnstruCode: lo.FromPtr(row.RefEnstruCode),
			RefUnitsCode:  lo.FromPtr(row.RefUnitsCode),
		})
	}

	return results, nil
}

func (r *Repository) UpsertPriceData(
	ctx context.Context,
	data *enstru_price_data.EnstruPriceData,
) error {
	const op = "enstru_price_data.Repository.UpsertPriceData"

	var medianPrice pgtype.Numeric
	if data.MedianPrice != nil {
		value := strconv.FormatFloat(*data.MedianPrice, 'f', -1, 64)
		if err := medianPrice.Scan(value); err != nil {
			return fmt.Errorf("%s: scan median price: %w", op, err)
		}
	}

	id, err := r.queries.UpsertPriceData(ctx, db.UpsertPriceDataParams{
		RefEnstruCode: data.RefEnstruCode,
		RefUnitsCode:  data.RefUnitsCode,
		Year:          int32(data.Year),
		Data:          data.Data,
		MedianPrice:   medianPrice,
	})
	if err != nil {
		return fmt.Errorf("%s: upsert price data: %w", op, err)
	}
	data.ID = id

	logger.Info(ctx, "Upserted price data",
		"op", op,
		"id", data.ID,
		"enstru", data.RefEnstruCode,
		"unit", data.RefUnitsCode,
		"year", data.Year,
		"median_price", data.MedianPrice,
	)

	return nil
}

// SavePriceReport saves a price report to the database.
func (r *Repository) SavePriceReport(ctx context.Context, report *goszakup.PriceReport) error {
	const op = "enstru_price_data.Repository.SavePriceReport"

	prices := make([]*float64, len(report.Records))
	for i, record := range report.Records {
		prices[i] = record.AvgPriceContract
	}

	median := enstru_price_data.CalculateMedian(prices)

	recordsJSON, err := json.Marshal(report.Records)
	if err != nil {
		return fmt.Errorf("%s: marshal records: %w", op, err)
	}

	data := &enstru_price_data.EnstruPriceData{
		RefEnstruCode: report.Enstru,
		RefUnitsCode:  report.Unit,
		Year:          report.Year,
		Data:          recordsJSON,
		MedianPrice:   median,
	}

	return r.UpsertPriceData(ctx, data)
}
