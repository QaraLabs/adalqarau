package anomalous_prices

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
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
	RegionID            int
	Year                int
	Status              int
	Reason              *string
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
		"id", "contract_id", "contract_plan_id",
		"ref_enstru_code", "ref_units_code",
		"actual_price", "median_price", "deviation_percentage",
		"customer_bin", "supplier_bin", "region_id", "year", "status", "reason",
	).From("anomalous_prices")

	// Apply filters
	// Status filtering: filter by specific status, or default to IN_REVIEW (1)
	const statusInReview = 1
	if params.Status != nil && *params.Status > 0 {
		baseQuery = baseQuery.Where(sq.Eq{"status": *params.Status})
	} else {
		baseQuery = baseQuery.Where(sq.Eq{"status": statusInReview})
	}

	if params.Year != nil {
		baseQuery = baseQuery.Where(sq.Eq{"year": *params.Year})
	}

	const (
		deviationTypeOverpriced  = 1
		deviationTypeUnderpriced = 2
	)

	if params.DeviationType != nil && *params.DeviationType != 0 {
		switch *params.DeviationType {
		case deviationTypeOverpriced: // OVERPRICED: actual_price >= median_price
			baseQuery = baseQuery.Where(sq.GtOrEq{"actual_price": sq.Expr("median_price")})
		case deviationTypeUnderpriced: // UNDERPRICED: actual_price < median_price
			baseQuery = baseQuery.Where(sq.Lt{"actual_price": sq.Expr("median_price")})
		}
	}

	if params.Search != nil && *params.Search != "" {
		searchValue := "%" + *params.Search + "%"
		if params.SearchVariant != nil {
			switch *params.SearchVariant {
			case "CUSTOMER":
				baseQuery = baseQuery.Where(sq.ILike{"customer_bin": searchValue})
			case "SUPPLIER":
				baseQuery = baseQuery.Where(sq.ILike{"supplier_bin": searchValue})
			case "ID":
				baseQuery = baseQuery.Where(sq.ILike{"CAST(contract_id AS TEXT)": searchValue})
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

	// Apply sorting
	if params.SortField != nil && *params.SortField != "" {
		order := "ASC"
		if params.SortOrder != nil && *params.SortOrder == "DESC" {
			order = "DESC"
		}
		baseQuery = baseQuery.OrderBy(*params.SortField + " " + order)
	} else {
		baseQuery = baseQuery.OrderBy("deviation_percentage DESC")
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
			&item.CustomerBin, &item.SupplierBin, &item.RegionID, &item.Year, &item.Status, &item.Reason,
		); scanErr != nil {
			return nil, 0, fmt.Errorf("scan: %w", scanErr)
		}
		results = append(results, item)
	}

	return results, totalCount, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id int64, status int, reason *string) error {
	query, args, err := sq.Update("anomalous_prices").
		Set("status", status).
		Set("reason", reason).
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}

	_, err = r.pool.Exec(ctx, query, args...)
	return err
}
