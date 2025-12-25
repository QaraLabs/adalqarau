package frequent_cobidders

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

// GetFrequentCobidders retrieves a list of frequent co-bidder pairs based on filters.
func (r *Repository) GetFrequentCobidders(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, error) {
	const op = "Repository.GetFrequentCobidders"

	queryBuilder := r.buildSelectQuery(filter)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build SQL: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	defer rows.Close()

	return r.scanCobidders(rows, op)
}

func (r *Repository) buildSelectQuery(filter export.GetIndicatorFilter) squirrel.SelectBuilder {
	queryBuilder := r.sb.Select(
		"fc.id", "fc.participant_bin_1", "fc.participant_bin_2", "fc.joint_tender_count",
		"fc.participant_1_total", "fc.participant_2_total", "fc.participant_1_percentage",
		"fc.participant_2_percentage", "fc.max_percentage", "fc.region_id", "fc.year",
		"fc.status", "COALESCE(fc.reason, '')", "fc.assigned_to", "u.name AS assigned_to_name",
		"fc.hidden",
	).From("frequent_cobidders fc").
		LeftJoin("users u ON fc.assigned_to = u.username")

	queryBuilder = r.applyFilters(queryBuilder, filter)
	queryBuilder = r.applyPagination(queryBuilder, filter)

	return queryBuilder
}

func (r *Repository) applyFilters(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
) squirrel.SelectBuilder {
	// Apply status filtering:
	// - If Status > 0, filter by specific status
	// - If Status == 0 (UNSPECIFIED), show all statuses (no filter)
	if filter.Status > 0 {
		qb = qb.Where(squirrel.Eq{"fc.status": filter.Status})
	}
	// When not exporting (filter.Hidden = false), exclude hidden records
	if !filter.Hidden {
		qb = qb.Where(squirrel.Eq{"fc.hidden": false})
	}
	if len(filter.Regions) > 0 {
		qb = qb.Where(squirrel.Eq{"fc.region_id": filter.Regions})
	}
	if filter.Year != 0 {
		qb = qb.Where(squirrel.Eq{"fc.year": filter.Year})
	}
	if !filter.SearchText.IsEmpty() {
		var searchConditions squirrel.Or
		if filter.SearchText.Customer != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"fc.participant_bin_1": "%" + filter.SearchText.Customer + "%"},
			)
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"fc.participant_bin_2": "%" + filter.SearchText.Customer + "%"},
			)
		}
		if filter.SearchText.Supplier != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"fc.participant_bin_1": "%" + filter.SearchText.Supplier + "%"},
			)
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"fc.participant_bin_2": "%" + filter.SearchText.Supplier + "%"},
			)
		}
		if filter.SearchText.ID != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"CAST(fc.id AS TEXT)": filter.SearchText.ID + "%"},
			)
		}
		if len(searchConditions) > 0 {
			qb = qb.Where(searchConditions)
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
	if len(filter.SortCriteria) > 0 {
		for _, criterion := range filter.SortCriteria {
			qb = qb.OrderBy(criterion)
		}
	} else {
		qb = qb.OrderBy("max_percentage DESC", "id DESC")
	}
	return qb.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
}

func (r *Repository) scanCobidders(
	rows pgx.Rows,
	op string,
) ([]analysis.FrequentCobidder, error) {
	var cobidders []analysis.FrequentCobidder
	for rows.Next() {
		var c analysis.FrequentCobidder
		var reason string
		if scanErr := rows.Scan(
			&c.ID, &c.ParticipantBIN1, &c.ParticipantBIN2, &c.JointTenderCount,
			&c.Participant1Total, &c.Participant2Total, &c.Participant1Percentage,
			&c.Participant2Percentage, &c.MaxPercentage, &c.RegionID, &c.Year,
			&c.Status, &reason, &c.AssignedTo, &c.AssignedToName, &c.Hidden,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: failed to scan row: %w", op, scanErr)
		}
		if reason != "" {
			c.Reason = &reason
		}
		cobidders = append(cobidders, c)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: error iterating rows: %w", op, rowsErr)
	}
	return cobidders, nil
}

// GetTotalCount returns the total count of frequent co-bidders matching the filter.
func (r *Repository) GetTotalCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "Repository.GetTotalCount"

	queryBuilder := r.sb.Select("COUNT(*)").From("frequent_cobidders")

	// Apply status filtering (same logic as GetFrequentCobidders)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"status": filter.Status})
	}
	// When not exporting (filter.Hidden = false), exclude hidden records
	if !filter.Hidden {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"hidden": false})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"year": filter.Year})
	}

	if !filter.SearchText.IsEmpty() {
		var searchConditions squirrel.Or
		if filter.SearchText.Customer != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"participant_bin_1": "%" + filter.SearchText.Customer + "%"},
			)
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"participant_bin_2": "%" + filter.SearchText.Customer + "%"},
			)
		}
		if filter.SearchText.Supplier != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"participant_bin_1": "%" + filter.SearchText.Supplier + "%"},
			)
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"participant_bin_2": "%" + filter.SearchText.Supplier + "%"},
			)
		}
		if filter.SearchText.ID != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"CAST(id AS TEXT)": filter.SearchText.ID + "%"},
			)
		}
		if len(searchConditions) > 0 {
			queryBuilder = queryBuilder.Where(searchConditions)
		}
	}

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: failed to build SQL: %w", op, err)
	}

	var count int64
	if scanErr := r.pool.QueryRow(ctx, query, args...).Scan(&count); scanErr != nil {
		return 0, fmt.Errorf("%s: failed to get count: %w", op, scanErr)
	}

	return count, nil
}

// GetAvailableYears returns the list of years with available frequent co-bidders data.
func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "Repository.GetAvailableYears"

	const query = "SELECT DISTINCT year FROM frequent_cobidders ORDER BY year DESC"

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to query years: %w", op, err)
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		if scanErr := rows.Scan(&year); scanErr != nil {
			return nil, fmt.Errorf("%s: failed to scan year: %w", op, scanErr)
		}
		years = append(years, year)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: error iterating years: %w", op, rowsErr)
	}

	return years, nil
}
