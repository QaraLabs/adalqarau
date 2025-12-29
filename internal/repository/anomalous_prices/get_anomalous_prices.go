package anomalous_prices

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"

	"github.com/DACA-Project/daca-api/internal/model/company"
)

type AnomalousPrice struct {
	ID                  int64
	ContractID          int64
	ContractPlanID      int64
	RefEnstruCode       string
	RefUnitsCode        string
	ActualPrice         float64
	MedianPrice         float64
	DeviationPercentage float64
	CustomerBin         string
	SupplierBin         string
	Customer            *company.Company
	Supplier            *company.Company
	RegionID            int
	Year                int
	Status              int
	Reason              *string
	AssignedTo          *string
	AssignedToName      *string
}

type GetParams struct {
	Page          int
	Limit         int
	Year          *int
	Search        *string
	SearchVariant *string // "CUSTOMER" | "SUPPLIER" | "ID"
	DeviationType *int    // 0=ALL, 1=OVERPRICED, 2=UNDERPRICED
	SortField     *string
	SortOrder     *string // "ASC" | "DESC"
	Status        *int    // 0=ALL, 1=IN_REVIEW, 2=IN_PROGRESS, 3=DONE, 4=CANCELLED
}

//nolint:gocognit // Complex query building with multiple filters and conditions
func (r *Repository) GetAnomalousPrices(
	ctx context.Context,
	params GetParams,
) ([]AnomalousPrice, int, error) {
	baseQuery := sq.Select(
		"ap.id", "ap.contract_id", "ap.contract_plan_id",
		"ap.ref_enstru_code", "ap.ref_units_code",
		"ap.actual_price", "ap.median_price", "ap.deviation_percentage",
		"ap.customer_bin", "ap.supplier_bin", "ap.region_id", "ap.year",
		"ap.status", "ap.reason", "ap.assigned_to", "u.name AS assigned_to_name",
	).From("anomalous_prices ap").
		LeftJoin("users u ON ap.assigned_to = u.username")

	// Apply filters
	// Status filtering: filter by specific status, or default to IN_REVIEW (1)
	const statusInReview = 1
	if params.Status != nil && *params.Status > 0 {
		baseQuery = baseQuery.Where(sq.Eq{"ap.status": *params.Status})
	} else {
		baseQuery = baseQuery.Where(sq.Eq{"ap.status": statusInReview})
	}

	if params.Year != nil {
		baseQuery = baseQuery.Where(sq.Eq{"ap.year": *params.Year})
	}

	const (
		deviationTypeOverpriced  = 1
		deviationTypeUnderpriced = 2
	)

	if params.DeviationType != nil && *params.DeviationType != 0 {
		switch *params.DeviationType {
		case deviationTypeOverpriced: // OVERPRICED: actual_price >= median_price
			baseQuery = baseQuery.Where(sq.GtOrEq{"ap.actual_price": sq.Expr("ap.median_price")})
		case deviationTypeUnderpriced: // UNDERPRICED: actual_price < median_price
			baseQuery = baseQuery.Where(sq.Lt{"ap.actual_price": sq.Expr("ap.median_price")})
		}
	}

	if params.Search != nil && *params.Search != "" {
		searchValue := "%" + *params.Search + "%"
		if params.SearchVariant != nil {
			switch *params.SearchVariant {
			case "CUSTOMER":
				baseQuery = baseQuery.Where(sq.ILike{"ap.customer_bin": searchValue})
			case "SUPPLIER":
				baseQuery = baseQuery.Where(sq.ILike{"ap.supplier_bin": searchValue})
			case "ID":
				baseQuery = baseQuery.Where(sq.ILike{"CAST(ap.contract_id AS TEXT)": searchValue})
			}
		}
	}

	// Get total count
	countQuery, countArgs, _ := baseQuery.PlaceholderFormat(sq.Dollar).ToSql()
	countQuery = "SELECT COUNT(*) FROM (" + countQuery + ") as cnt"
	var totalCount int
	if err := r.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&totalCount); err != nil {
		return nil, 0, fmt.Errorf("count query: %w", err)
	}

	// Apply sorting - map sort field names to actual column names
	sortFieldMap := map[string]string{
		"DEVIATION_PERCENTAGE": "deviation_percentage",
		"ACTUAL_PRICE":         "actual_price",
		"MEDIAN_PRICE":         "median_price",
		"ID":                   "contract_id",
	}

	if params.SortField != nil && *params.SortField != "" {
		order := "ASC"
		if params.SortOrder != nil && *params.SortOrder == "DESC" {
			order = "DESC"
		}
		columnName := sortFieldMap[*params.SortField]
		if columnName == "" {
			columnName = "deviation_percentage" // fallback
		}
		baseQuery = baseQuery.OrderBy("ap." + columnName + " " + order)
	} else {
		baseQuery = baseQuery.OrderBy("ap.deviation_percentage DESC")
	}

	// Apply pagination
	offset := (params.Page - 1) * params.Limit
	baseQuery = baseQuery.Limit(uint64(params.Limit)).Offset(uint64(offset))

	query, args, err := baseQuery.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	var results []AnomalousPrice
	for rows.Next() {
		var item AnomalousPrice
		if scanErr := rows.Scan(
			&item.ID, &item.ContractID, &item.ContractPlanID,
			&item.RefEnstruCode, &item.RefUnitsCode,
			&item.ActualPrice, &item.MedianPrice, &item.DeviationPercentage,
			&item.CustomerBin, &item.SupplierBin, &item.RegionID, &item.Year,
			&item.Status, &item.Reason, &item.AssignedTo, &item.AssignedToName,
		); scanErr != nil {
			return nil, 0, fmt.Errorf("scan: %w", scanErr)
		}
		results = append(results, item)
	}

	return results, totalCount, nil
}

func (r *Repository) UpdateStatus(
	ctx context.Context,
	id int64,
	status int,
	reason *string,
	username string,
) error {
	const (
		statusInReview   = 1
		statusInProgress = 2
	)
	const indicatorAnomalousPrices = 8

	builder := sq.Update("anomalous_prices").
		Set("status", status).
		Where(sq.Eq{"id": id})

	// Only update reason if provided, or clear it when returning to IN_REVIEW
	if reason != nil {
		builder = builder.Set("reason", reason)
	} else if status == statusInReview {
		builder = builder.Set("reason", nil)
	}

	// Set assigned_to when taking in progress, clear when returning to IN_REVIEW
	if status == statusInProgress {
		builder = builder.Set("assigned_to", username)
	} else if status == statusInReview {
		builder = builder.Set("assigned_to", nil)
	}

	query, args, err := builder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}

	_, err = r.pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	// Insert into indicator_events, avoiding duplicates
	eventQuery := `
		WITH last_event AS (
			SELECT status, reason FROM indicator_events
			WHERE indicator = $1 AND indicator_id = $2
			ORDER BY id DESC LIMIT 1
		)
		INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
		SELECT $1, $2, $3, $4, NOW(), $5
		WHERE NOT EXISTS (
			SELECT 1 FROM last_event
			WHERE last_event.status = $3
			AND COALESCE(last_event.reason, '') = COALESCE($5, '')
		)
	`
	_, err = r.pool.Exec(ctx, eventQuery, indicatorAnomalousPrices, id, status, username, reason)
	return err
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	query := `SELECT DISTINCT year FROM anomalous_prices ORDER BY year DESC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query years: %w", err)
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		if scanErr := rows.Scan(&year); scanErr != nil {
			return nil, fmt.Errorf("scan year: %w", scanErr)
		}
		years = append(years, year)
	}
	return years, nil
}
