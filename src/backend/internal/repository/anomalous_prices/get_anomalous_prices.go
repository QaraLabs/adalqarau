package anomalous_prices

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	sq "github.com/Masterminds/squirrel"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
)

const (
	primaryMedianPriceExpr    = "COALESCE(ap.goszakup_median_price, ap.enstru_median_price)"
	primaryDeviationPctExpr   = "CASE WHEN ap.goszakup_median_price IS NOT NULL THEN ap.goszakup_deviation_pct ELSE ap.enstru_deviation_pct END"
	defaultDeviationSortField = "DEVIATION_PERCENTAGE"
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
	const op = "anomalous_prices.Repository.GetAnomalousPrices"

	baseQuery := r.buildBaseQuery()
	baseQuery = r.applyFilters(baseQuery, params)

	countQuery := r.buildCountQuery()
	countQuery = r.applyFilters(countQuery, params)
	totalCount, err := r.getTotalCount(ctx, countQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	baseQuery = r.applySorting(baseQuery, params)
	baseQuery = r.applyPagination(baseQuery, params)

	results, err := r.executeQuery(ctx, baseQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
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

func (r *Repository) buildCountQuery() sq.SelectBuilder {
	return sq.Select("COUNT(*)").From("indicators.anomalous_prices ap")
}

func (r *Repository) applyFilters(query sq.SelectBuilder, params GetParams) sq.SelectBuilder {
	query = query.Where(sq.Eq{"ap.hidden": false})
	const statusInReview = 1
	if params.Status != nil {
		// Status 0 means ALL (no filter).
		if *params.Status > 0 {
			query = query.Where(sq.Eq{"ap.status": *params.Status})
		}
	} else {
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
			query = query.Where(
				sq.Expr(
					"ap.actual_price >= " + primaryMedianPriceExpr,
				),
			)
		case deviationTypeUnderpriced:
			query = query.Where(
				sq.Expr(
					"ap.actual_price < " + primaryMedianPriceExpr,
				),
			)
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
				if id, err := strconv.ParseInt(strings.TrimSpace(*search), 10, 64); err == nil {
					query = query.Where(sq.Or{
						sq.Eq{"ap.id": id},
						sq.Eq{"ap.contract_id": id},
					})
				} else {
					query = query.Where(sq.Or{
						sq.ILike{"CAST(ap.id AS TEXT)": searchValue},
						sq.ILike{"CAST(ap.contract_id AS TEXT)": searchValue},
					})
				}
			}
		}
	}
	return query
}

func (r *Repository) getTotalCount(ctx context.Context, query sq.SelectBuilder) (int, error) {
	countQuery, countArgs, err := query.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return 0, fmt.Errorf("build count query: %w", err)
	}
	var totalCount int
	if scanErr := r.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&totalCount); scanErr != nil {
		return 0, fmt.Errorf("count query: %w", scanErr)
	}
	return totalCount, nil
}

func (r *Repository) applySorting(query sq.SelectBuilder, params GetParams) sq.SelectBuilder {
	sortFieldMap := map[string]string{
		defaultDeviationSortField:       primaryDeviationPctExpr,
		"ENSTRU_DEVIATION_PERCENTAGE":   "ap.enstru_deviation_pct",
		"GOSZAKUP_DEVIATION_PERCENTAGE": "ap.goszakup_deviation_pct",
		"ACTUAL_PRICE":                  "ap.actual_price",
		"ENSTRU_MEDIAN_PRICE":           "ap.enstru_median_price",
		"GOSZAKUP_MEDIAN_PRICE":         "ap.goszakup_median_price",
		"ID":                            "ap.contract_id",
	}

	if params.SortField != nil && *params.SortField != "" {
		order := "ASC"
		if params.SortOrder != nil && *params.SortOrder == "DESC" {
			order = "DESC"
		}
		columnExpr := sortFieldMap[*params.SortField]
		if columnExpr == "" {
			columnExpr = sortFieldMap[defaultDeviationSortField]
		}
		query = query.OrderBy(columnExpr + " " + order)
	} else {
		query = query.OrderBy(sortFieldMap[defaultDeviationSortField] + " DESC")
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
	const op = "anomalous_prices.Repository.UpdateStatus"

	const indicatorAnomalousPrices = 8

	err := r.queries.UpdateAnomalousPriceStatus(ctx, db.UpdateAnomalousPriceStatusParams{
		Indicator: int32(indicatorAnomalousPrices),
		ID:        id,
		Status:    int32(status),
		Username:  username,
		Reason:    reason,
		ReasonSet: reason != nil,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "anomalous_prices.Repository.GetAvailableYears"

	years, err := r.queries.ListAvailableAnomalousPriceYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: query years: %w", op, err)
	}
	return years, nil
}
