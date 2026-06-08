package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/Masterminds/squirrel"
)

func (r *Repository) GetCustomerSupplierPairs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.CustomerSupplierPair, error) {
	const op = "repository.Repository.GetCustomerSupplierPairs"

	queryBuilder := r.sb.Select(
		"csp.id",
		"csp.customer_bin",
		"csp.supplier_bin",
		"csp.count",
		"csp.customer_percentage",
		"csp.supplier_percentage",
		"csp.status",
		"csp.reason",
		"csp.assigned_to",
		"u.name AS assigned_to_name",
		"csp.hidden",
		"csp.year",
	).
		From("partnerships.partnership_intensity_years AS csp").
		LeftJoin("users AS u ON csp.assigned_to = u.username")

	queryBuilder = r.applyFilters(queryBuilder, filter, "csp.")
	queryBuilder = r.applyPagination(queryBuilder, filter)

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var pairs []analysis.CustomerSupplierPair
	for rows.Next() {
		var pair analysis.CustomerSupplierPair
		if err = rows.Scan(
			&pair.ID,
			&pair.CustomerBIN,
			&pair.SupplierBIN,
			&pair.Count,
			&pair.CustomerPercentage,
			&pair.SupplierPercentage,
			&pair.Status,
			&pair.Reason,
			&pair.AssignedTo,
			&pair.AssignedToName,
			&pair.Hidden,
			&pair.Year,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		pairs = append(pairs, pair)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return pairs, nil
}

func (r *Repository) applyFilters(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
	prefix string,
) squirrel.SelectBuilder {
	if filter.Status > 0 {
		qb = qb.Where(squirrel.Eq{prefix + "status": filter.Status})
	}
	if !filter.Hidden {
		qb = qb.Where(squirrel.Eq{prefix + "hidden": false})
	}
	if len(filter.Regions) > 0 {
		qb = qb.Where(squirrel.Eq{prefix + "region_id": filter.Regions.ToInt32s()})
	}

	// Apply year filter based on YearFilterMode
	switch filter.YearFilterMode {
	case export.YearFilterModeAllTimeOnly:
		// Query only all-time records (year=0 in DB)
		qb = qb.Where(squirrel.Eq{prefix + "year": 0})
	case export.YearFilterModeYearlyOnly:
		// Query only yearly records (year>0 in DB)
		qb = qb.Where(squirrel.Gt{prefix + "year": 0})
	case export.YearFilterModeDefault:
		// Default behavior: Year=0 means no filter, Year>0 filters specific year
		if filter.Year != 0 {
			qb = qb.Where(squirrel.Eq{prefix + "year": filter.Year})
		}
	}
	return qb
}

func (r *Repository) applyPagination(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
) squirrel.SelectBuilder {
	if filter.IsFetchAll {
		return qb
	}

	searchConditions := r.buildSearchConditions(filter.SearchText, "csp.")
	if len(searchConditions) > 0 {
		qb = qb.Where(searchConditions)
	}

	for _, criterion := range filter.SortCriteria {
		qb = qb.OrderBy(normalizePartnershipSort(criterion))
	}

	return qb.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
}

func (r *Repository) buildSearchConditions(
	searchText export.SortOption,
	prefix string,
) squirrel.And {
	if searchText.IsEmpty() {
		return nil
	}

	var conditions squirrel.And
	if searchText.Customer != "" {
		conditions = append(conditions,
			squirrel.ILike{prefix + "customer_bin": searchText.Customer + "%"})
	}
	if searchText.Supplier != "" {
		conditions = append(conditions,
			squirrel.ILike{prefix + "supplier_bin": searchText.Supplier + "%"})
	}
	if searchText.ID != "" {
		id, err := strconv.ParseInt(strings.TrimSpace(searchText.ID), 10, 64)
		if err == nil {
			conditions = append(conditions, squirrel.Eq{prefix + "id": id})
			return conditions
		}
		conditions = append(conditions,
			squirrel.Expr(fmt.Sprintf("CAST(%sid AS TEXT) ILIKE ?", prefix), searchText.ID+"%"))
	}
	return conditions
}

func normalizePartnershipSort(criterion string) string {
	if strings.Contains(criterion, "customer_percentage DESC NULLS LAST") {
		return strings.ReplaceAll(
			criterion,
			"customer_percentage DESC NULLS LAST",
			"customer_percentage DESC",
		)
	}
	if strings.Contains(criterion, "CASE WHEN customer_bin") {
		return strings.ReplaceAll(criterion, " ASC NULLS LAST", " ASC")
	}
	return criterion
}

func (r *Repository) GetTotalCustomerSupplierPairsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "repository.Repository.GetTotalCustomerSupplierPairsCount"

	queryBuilder := r.sb.Select("COUNT(*)").From("partnerships.partnership_intensity_years")
	queryBuilder = r.applyFilters(queryBuilder, filter, "")

	searchConditions := r.buildSearchConditions(filter.SearchText, "")
	if len(searchConditions) > 0 {
		queryBuilder = queryBuilder.Where(searchConditions)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	var count int64
	if err = r.pool.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}
