package enstrupricedata

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
)

type Service struct {
	queries Queries
}

func NewService(queries Queries) *Service {
	return &Service{queries: queries}
}

func (r *Service) GetDistinctEnstruCodes(
	ctx context.Context,
	limit, offset int,
) ([]model.EnstruWithUnit, error) {
	const op = "enstru_price_data.Service.GetDistinctEnstruCodes"

	rows, err := r.queries.ListDistinctEnstruCodes(ctx, db.ListDistinctEnstruCodesParams{
		LimitCount:  int32(limit),
		OffsetCount: int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("%s: query distinct enstru codes: %w", op, err)
	}

	return lo.Map(
		rows,
		func(row db.ListDistinctEnstruCodesRow, _ int) model.EnstruWithUnit {
			return model.EnstruWithUnit{
				RefEnstruCode: lo.FromPtr(row.RefEnstruCode),
				RefUnitsCode:  lo.FromPtr(row.RefUnitsCode),
			}
		},
	), nil
}

func (r *Service) GetExistingYears(ctx context.Context, enstru, unit string) ([]int, error) {
	const op = "enstru_price_data.Service.GetExistingYears"

	years, err := r.queries.ListExistingEnstruYears(ctx, db.ListExistingEnstruYearsParams{
		RefEnstruCode: enstru,
		RefUnitsCode:  unit,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: query existing years: %w", op, err)
	}

	return lo.Map(years, func(year int32, _ int) int { return int(year) }), nil
}

func (r *Service) GetDistinctUnitsForEnstru(
	ctx context.Context,
	enstruCode string,
) ([]string, error) {
	const op = "enstru_price_data.Service.GetDistinctUnitsForEnstru"

	units, err := r.queries.ListDistinctUnitsForEnstru(ctx, &enstruCode)
	if err != nil {
		return nil, fmt.Errorf("%s: query distinct units: %w", op, err)
	}

	return lo.Map(units, func(unit *string, _ int) string { return lo.FromPtr(unit) }), nil
}

func (r *Service) HasPriceData(
	ctx context.Context,
	enstru, unit string,
	year int,
) (bool, error) {
	const op = "enstru_price_data.Service.HasPriceData"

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

func (r *Service) GetContractPlansBatch(ctx context.Context, lastID int64, limit int) ([]struct {
	ID            int64
	RefEnstruCode string
	RefUnitsCode  string
}, error) {
	rows, err := r.queries.ListContractPlansBatch(ctx, db.ListContractPlansBatchParams{
		LastID:     lastID,
		LimitCount: int32(limit),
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

func (r *Service) UpsertPriceData(
	ctx context.Context,
	data *model.EnstruPriceData,
) error {
	const op = "enstru_price_data.Service.UpsertPriceData"

	var medianPrice pgtype.Numeric
	if data.MedianPrice != nil {
		value := strconv.FormatFloat(*data.MedianPrice, 'f', -1, 64)
		if err := medianPrice.Scan(value); err != nil {
			return fmt.Errorf("%s: scan median price: %w", op, err)
		}
	}

	// Reference prices feed the anomalous-price step; see contract.Repository.markIngestion.
	if err := r.queries.BumpIngestionGeneration(ctx); err != nil {
		return fmt.Errorf("%s: mark ingestion: %w", op, err)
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
	if err = r.queries.BumpIngestionGeneration(ctx); err != nil {
		return fmt.Errorf("%s: mark ingestion: %w", op, err)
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
func (r *Service) SavePriceReport(ctx context.Context, report *model.PriceReport) error {
	const op = "enstru_price_data.Service.SavePriceReport"

	prices := make([]*float64, len(report.Records))
	for i, record := range report.Records {
		prices[i] = record.AvgPriceContract
	}

	median := model.CalculateMedian(prices)

	recordsJSON, err := json.Marshal(report.Records)
	if err != nil {
		return fmt.Errorf("%s: marshal records: %w", op, err)
	}

	data := &model.EnstruPriceData{
		RefEnstruCode: report.Enstru,
		RefUnitsCode:  report.UnitCode,
		Year:          report.Year,
		Data:          recordsJSON,
		MedianPrice:   median,
	}

	return r.UpsertPriceData(ctx, data)
}
