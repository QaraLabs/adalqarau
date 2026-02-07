package enstru_price_data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca/src/backend/internal/adapter/goszakup"
	"github.com/DACA-Project/daca/src/backend/internal/model/enstru_price_data"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	pool database.DBPool
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}

// GetDistinctEnstruCodes returns distinct ENSTRU codes with their units from contract_plans.
func (r *Repository) GetDistinctEnstruCodes(
	ctx context.Context,
	limit, offset int,
) ([]enstru_price_data.EnstruWithUnit, error) {
	query := `
		SELECT DISTINCT
			ref_enstru_code,
			ref_units_code
		FROM contract_plans
		WHERE ref_enstru_code IS NOT NULL
			AND ref_units_code IS NOT NULL
			AND LENGTH(ref_enstru_code) > 0
			AND LENGTH(ref_units_code) > 0
		ORDER BY ref_enstru_code, ref_units_code
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query distinct enstru codes: %w", err)
	}
	defer rows.Close()

	var results []enstru_price_data.EnstruWithUnit
	for rows.Next() {
		var item enstru_price_data.EnstruWithUnit
		if scanErr := rows.Scan(&item.RefEnstruCode, &item.RefUnitsCode); scanErr != nil {
			return nil, fmt.Errorf("scan row: %w", scanErr)
		}
		results = append(results, item)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("rows error: %w", rowsErr)
	}

	return results, nil
}

// GetExistingYears returns years that already have data for a given ENSTRU code and unit.
func (r *Repository) GetExistingYears(ctx context.Context, enstru, unit string) ([]int, error) {
	query, args, err := sq.Select("year").
		From("enstru_price_data").
		Where(sq.Eq{
			"ref_enstru_code": enstru,
			"ref_units_code":  unit,
		}).
		OrderBy("year ASC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query existing years: %w", err)
	}
	defer rows.Close()

	var years []int
	for rows.Next() {
		var year int
		if scanErr := rows.Scan(&year); scanErr != nil {
			return nil, fmt.Errorf("scan year: %w", scanErr)
		}
		years = append(years, year)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("rows error: %w", rowsErr)
	}

	return years, nil
}

// GetDistinctUnitsForEnstru returns distinct unit codes for a specific ENSTRU code from contract_plans.
func (r *Repository) GetDistinctUnitsForEnstru(
	ctx context.Context,
	enstruCode string,
) ([]string, error) {
	query := `
		SELECT DISTINCT ref_units_code
		FROM contract_plans
		WHERE ref_enstru_code = $1
			AND ref_units_code IS NOT NULL
			AND LENGTH(ref_units_code) > 0
		ORDER BY ref_units_code
	`

	rows, err := r.pool.Query(ctx, query, enstruCode)
	if err != nil {
		return nil, fmt.Errorf("query distinct units: %w", err)
	}
	defer rows.Close()

	var units []string
	for rows.Next() {
		var unit string
		if scanErr := rows.Scan(&unit); scanErr != nil {
			return nil, fmt.Errorf("scan unit: %w", scanErr)
		}
		units = append(units, unit)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("rows error: %w", rowsErr)
	}

	return units, nil
}

// HasPriceData checks if price data exists for a specific ENSTRU, unit, and year.
func (r *Repository) HasPriceData(
	ctx context.Context,
	enstru, unit string,
	year int,
) (bool, error) {
	query, args, err := sq.Select("1").
		From("enstru_price_data").
		Where(sq.Eq{
			"ref_enstru_code": enstru,
			"ref_units_code":  unit,
			"year":            year,
		}).
		Limit(1).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false, fmt.Errorf("build query: %w", err)
	}

	var exists int
	err = r.pool.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("check existence: %w", err)
	}

	return true, nil
}

// GetContractPlansBatch fetches a batch of contract_plans by ID for ENSTRU sync.
func (r *Repository) GetContractPlansBatch(ctx context.Context, lastID int64, limit int) ([]struct {
	ID            int64
	RefEnstruCode string
	RefUnitsCode  string
}, error) {
	query := `
		SELECT id, ref_enstru_code, ref_units_code
		FROM contract_plans
		WHERE id > $1
			AND ref_enstru_code IS NOT NULL
			AND ref_units_code IS NOT NULL
			AND LENGTH(ref_enstru_code) > 0
			AND LENGTH(ref_units_code) > 0
		ORDER BY id ASC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, lastID, limit)
	if err != nil {
		return nil, fmt.Errorf("query contract plans batch: %w", err)
	}
	defer rows.Close()

	var results []struct {
		ID            int64
		RefEnstruCode string
		RefUnitsCode  string
	}

	for rows.Next() {
		var item struct {
			ID            int64
			RefEnstruCode string
			RefUnitsCode  string
		}
		if scanErr := rows.Scan(&item.ID, &item.RefEnstruCode, &item.RefUnitsCode); scanErr != nil {
			return nil, fmt.Errorf("scan row: %w", scanErr)
		}
		results = append(results, item)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("rows error: %w", rowsErr)
	}

	return results, nil
}

// UpsertPriceData inserts or updates price data.
func (r *Repository) UpsertPriceData(
	ctx context.Context,
	data *enstru_price_data.EnstruPriceData,
) error {
	query := `
		INSERT INTO enstru_price_data (
			ref_enstru_code, ref_units_code, year, data, median_price, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (ref_enstru_code, ref_units_code, year)
		DO UPDATE SET
			data = EXCLUDED.data,
			median_price = EXCLUDED.median_price,
			updated_at = NOW()
		RETURNING id
	`

	err := r.pool.QueryRow(ctx, query,
		data.RefEnstruCode,
		data.RefUnitsCode,
		data.Year,
		data.Data,
		data.MedianPrice,
	).Scan(&data.ID)

	if err != nil {
		return fmt.Errorf("upsert price data: %w", err)
	}

	logger.Info(ctx, "Upserted price data",
		"id", data.ID,
		"enstru", data.RefEnstruCode,
		"unit", data.RefUnitsCode,
		"year", data.Year,
		"median_price", data.MedianPrice,
	)

	return nil
}

// GetMedianPrice returns the median price for a given ENSTRU code, unit, and year.
// Returns nil pointer without error if no data exists.
func (r *Repository) GetMedianPrice(
	ctx context.Context,
	enstru, unit string,
	year int,
) (*float64, error) {
	query, args, err := sq.Select("median_price").
		From("enstru_price_data").
		Where(sq.Eq{
			"ref_enstru_code": enstru,
			"ref_units_code":  unit,
			"year":            year,
		}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	var medianPrice *float64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&medianPrice)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil //nolint:nilnil // Valid to return nil pointer without error when no data exists
		}
		return nil, fmt.Errorf("query median price: %w", err)
	}

	return medianPrice, nil
}

// SavePriceReport saves a price report to the database.
func (r *Repository) SavePriceReport(ctx context.Context, report *goszakup.PriceReport) error {
	// Calculate median
	median := enstru_price_data.CalculateMedian(report.Records)

	// Marshal records to JSON
	recordsJSON, err := json.Marshal(report.Records)
	if err != nil {
		return fmt.Errorf("marshal records: %w", err)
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
