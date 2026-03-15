package anomalous_prices

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"

	"github.com/DACA-Project/daca/src/backend/internal/model/company"
)

type AnomalousPrice struct {
	ID                   int64
	ContractID           int64
	ContractPlanID       int64
	RefEnstruCode        string
	RefEnstruName        *string // ENS-TRU item name/description
	RefUnitsCode         string
	ActualPrice          float64
	EnstruMedianPrice    *float64 // Median from ENS-TRU registry
	EnstruDeviationPct   *float64 // Deviation from ENS-TRU median
	GoszakupMedianPrice  *float64 // Median from Goszakup contracts
	GoszakupDeviationPct *float64 // Deviation from Goszakup median
	CustomerBin          string
	SupplierBin          string
	Customer             *company.Company
	Supplier             *company.Company
	RegionID             int
	Year                 int
	Status               int
	Reason               *string
	AssignedTo           *string
	AssignedToName       *string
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
	TruCode       *string // Filter by TRU code prefix
	Regions       []int   // Filter by region IDs
}

func (r *Repository) GetAnomalousPrices(
	ctx context.Context,
	params GetParams,
) ([]AnomalousPrice, int, error) {
	baseQuery := r.buildBaseQuery()
	baseQuery = r.applyFilters(baseQuery, params)

	totalCount, err := r.getTotalCount(ctx, baseQuery)
	if err != nil {
		return nil, 0, err
	}

	baseQuery = r.applySorting(baseQuery, params)
	baseQuery = r.applyPagination(baseQuery, params)

	results, err := r.executeQuery(ctx, baseQuery)
	if err != nil {
		return nil, 0, err
	}

	return results, totalCount, nil
}

func (r *Repository) buildBaseQuery() sq.SelectBuilder {
	return sq.Select(
		"ap.id", "ap.contract_id", "ap.contract_plan_id",
		"ap.ref_enstru_code", "ap.ref_enstru_name", "ap.ref_units_code",
		"ap.actual_price",
		"ap.enstru_median_price", "ap.enstru_deviation_pct",
		"ap.goszakup_median_price", "ap.goszakup_deviation_pct",
		"ap.customer_bin", "ap.supplier_bin", "ap.region_id", "ap.year",
		"ap.status", "ap.reason", "ap.assigned_to", "u.name AS assigned_to_name",
	).From("indicators.anomalous_prices ap").
		LeftJoin("users u ON ap.assigned_to = u.username")
}

func (r *Repository) applyFilters(query sq.SelectBuilder, params GetParams) sq.SelectBuilder {
	query = query.Where(sq.Eq{"ap.hidden": false})
	const statusInReview = 1
	if params.Status != nil {
		// Status 0 means ALL (no filter), positive values filter by specific status
		if *params.Status > 0 {
			query = query.Where(sq.Eq{"ap.status": *params.Status})
		}
		// When *params.Status == 0, don't add any status filter (return all)
	} else {
		// Default to IN_REVIEW when status is not specified
		query = query.Where(sq.Eq{"ap.status": statusInReview})
	}

	if params.Year != nil {
		query = query.Where(sq.Eq{"ap.year": *params.Year})
	}

	if len(params.Regions) > 0 {
		query = query.Where(sq.Eq{"ap.region_id": params.Regions})
	}

	query = r.applyDeviationTypeFilter(query, params.DeviationType)
	query = r.applySearchFilter(query, params.Search, params.SearchVariant)
	query = r.applyTruCodeFilter(query, params.TruCode)

	return query
}

func (r *Repository) applyTruCodeFilter(query sq.SelectBuilder, truCode *string) sq.SelectBuilder {
	if truCode != nil && *truCode != "" {
		query = query.Where(sq.ILike{"ap.ref_enstru_code": *truCode + "%"})
	}
	return query
}

func (r *Repository) applyDeviationTypeFilter(
	query sq.SelectBuilder,
	deviationType *int,
) sq.SelectBuilder {
	const (
		deviationTypeOverpriced  = 1
		deviationTypeUnderpriced = 2
	)

	if deviationType != nil && *deviationType != 0 {
		switch *deviationType {
		case deviationTypeOverpriced:
			query = query.Where(sq.Expr("ap.actual_price >= COALESCE(ap.enstru_median_price, ap.goszakup_median_price)"))
		case deviationTypeUnderpriced:
			query = query.Where(sq.Expr("ap.actual_price < COALESCE(ap.enstru_median_price, ap.goszakup_median_price)"))
		}
	}
	return query
}

func (r *Repository) applySearchFilter(
	query sq.SelectBuilder,
	search, searchVariant *string,
) sq.SelectBuilder {
	if search != nil && *search != "" {
		searchValue := "%" + *search + "%"
		if searchVariant != nil {
			switch *searchVariant {
			case "CUSTOMER":
				query = query.Where(sq.ILike{"ap.customer_bin": searchValue})
			case "SUPPLIER":
				query = query.Where(sq.ILike{"ap.supplier_bin": searchValue})
			case "ID":
				query = query.Where(sq.ILike{"CAST(ap.contract_id AS TEXT)": searchValue})
			}
		}
	}
	return query
}

func (r *Repository) getTotalCount(ctx context.Context, query sq.SelectBuilder) (int, error) {
	countQuery, countArgs, _ := query.PlaceholderFormat(sq.Dollar).ToSql()
	countQuery = "SELECT COUNT(*) FROM (" + countQuery + ") as cnt"
	var totalCount int
	if err := r.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&totalCount); err != nil {
		return 0, fmt.Errorf("count query: %w", err)
	}
	return totalCount, nil
}

func (r *Repository) applySorting(query sq.SelectBuilder, params GetParams) sq.SelectBuilder {
	sortFieldMap := map[string]string{
		"DEVIATION_PERCENTAGE":          "GREATEST(COALESCE(enstru_deviation_pct, 0), COALESCE(goszakup_deviation_pct, 0))",
		"ENSTRU_DEVIATION_PERCENTAGE":   "enstru_deviation_pct",
		"GOSZAKUP_DEVIATION_PERCENTAGE": "goszakup_deviation_pct",
		"ACTUAL_PRICE":                  "actual_price",
		"ENSTRU_MEDIAN_PRICE":           "enstru_median_price",
		"GOSZAKUP_MEDIAN_PRICE":         "goszakup_median_price",
		"ID":                            "contract_id",
	}

	if params.SortField != nil && *params.SortField != "" {
		order := "ASC"
		if params.SortOrder != nil && *params.SortOrder == "DESC" {
			order = "DESC"
		}
		columnExpr := sortFieldMap[*params.SortField]
		if columnExpr == "" {
			columnExpr = "GREATEST(COALESCE(ap.enstru_deviation_pct, 0), COALESCE(ap.goszakup_deviation_pct, 0))"
		} else if len(columnExpr) > 0 && columnExpr[0] != 'G' {
			columnExpr = "ap." + columnExpr
		}
		query = query.OrderBy(columnExpr + " " + order)
	} else {
		query = query.OrderBy("GREATEST(COALESCE(ap.enstru_deviation_pct, 0), COALESCE(ap.goszakup_deviation_pct, 0)) DESC")
	}

	return query
}

func (r *Repository) applyPagination(query sq.SelectBuilder, params GetParams) sq.SelectBuilder {
	offset := (params.Page - 1) * params.Limit
	return query.Limit(uint64(params.Limit)).Offset(uint64(offset))
}

func (r *Repository) executeQuery(
	ctx context.Context,
	query sq.SelectBuilder,
) ([]AnomalousPrice, error) {
	sqlQuery, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.pool.Query(ctx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	var results []AnomalousPrice
	for rows.Next() {
		var item AnomalousPrice
		if scanErr := rows.Scan(
			&item.ID, &item.ContractID, &item.ContractPlanID,
			&item.RefEnstruCode, &item.RefEnstruName, &item.RefUnitsCode,
			&item.ActualPrice,
			&item.EnstruMedianPrice, &item.EnstruDeviationPct,
			&item.GoszakupMedianPrice, &item.GoszakupDeviationPct,
			&item.CustomerBin, &item.SupplierBin, &item.RegionID, &item.Year,
			&item.Status, &item.Reason, &item.AssignedTo, &item.AssignedToName,
		); scanErr != nil {
			return nil, fmt.Errorf("scan: %w", scanErr)
		}
		results = append(results, item)
	}

	return results, nil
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

	builder := sq.Update("indicators.anomalous_prices").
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
	query := `SELECT DISTINCT year FROM indicators.anomalous_prices WHERE hidden = false ORDER BY year DESC`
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
