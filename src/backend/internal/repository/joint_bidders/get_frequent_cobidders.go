package joint_bidders

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca/src/backend/internal/model/analysis"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

// Participant count constants.
const (
	participantCountDefault = 2
	participantCountTriple  = 3
	participantCountQuad    = 4
)

// BIN filter constants.
const (
	binFilterCountOne   = 1
	binFilterCountTwo   = 2
	binFilterCountThree = 3
	binFilterCountFour  = 4
	percentageMultiply  = 100
)

// GetFrequentCobidders retrieves a list of frequent co-bidder groups based on filters.
// The table is selected based on filter.ParticipantCount (2, 3, or 4).
func (r *Repository) GetFrequentCobidders(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, error) {
	participantCount := filter.ParticipantCount
	if participantCount == 0 {
		participantCount = participantCountDefault
	}

	switch participantCount {
	case participantCountTriple:
		return r.getFrequentCobidders3(ctx, filter)
	case participantCountQuad:
		return r.getFrequentCobidders4(ctx, filter)
	default:
		return r.getFrequentCobidders2(ctx, filter)
	}
}

// getFrequentCobidders2 retrieves pairs from partnerships.joint_bidders_2_years table.
func (r *Repository) getFrequentCobidders2(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, error) {
	const op = "Repository.getFrequentCobidders2"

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

// getFrequentCobidders3 retrieves triples from partnerships.joint_bidders_3_years table.
func (r *Repository) getFrequentCobidders3(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, error) {
	const op = "Repository.getFrequentCobidders3"

	queryBuilder := r.buildSelectQuery3(filter)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build SQL: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	defer rows.Close()

	return r.scanCobidders3(rows, op)
}

// getFrequentCobidders4 retrieves quadruples from partnerships.joint_bidders_4_years table.
func (r *Repository) getFrequentCobidders4(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, error) {
	const op = "Repository.getFrequentCobidders4"

	queryBuilder := r.buildSelectQuery4(filter)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build SQL: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	defer rows.Close()

	return r.scanCobidders4(rows, op)
}

func (r *Repository) buildSelectQuery(filter export.GetIndicatorFilter) squirrel.SelectBuilder {
	queryBuilder := r.sb.Select(
		"fc.id", "fc.participant_bin_1", "fc.participant_bin_2", "fc.joint_tender_count",
		"fc.participant_1_total", "fc.participant_2_total", "fc.participant_1_percentage",
		"fc.participant_2_percentage", "fc.max_percentage", "fc.region_id", "fc.year",
		"fc.status", "COALESCE(fc.reason, '')", "fc.assigned_to", "u.name AS assigned_to_name",
		"fc.hidden",
	).From("partnerships.joint_bidders_2_years fc").
		LeftJoin("users u ON fc.assigned_to = u.username")

	queryBuilder = r.applyFilters(queryBuilder, filter, true)
	queryBuilder = r.applyPagination(queryBuilder, filter)

	return queryBuilder
}

func (r *Repository) applyFilters(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
	withAlias bool,
) squirrel.SelectBuilder {
	prefix := ""
	if withAlias {
		prefix = "fc."
	}

	if filter.Status > 0 {
		qb = qb.Where(squirrel.Eq{prefix + "status": filter.Status})
	}
	if !filter.Hidden {
		qb = qb.Where(squirrel.Eq{prefix + "hidden": false})
	}
	if len(filter.Regions) > 0 {
		qb = qb.Where(squirrel.Eq{prefix + "region_id": filter.Regions})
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

	// Apply BIN filter based on number of BINs provided
	if len(filter.FilterBINs) == binFilterCountOne {
		// 1 BIN: show pairs where at least one participant matches
		qb = qb.Where(squirrel.Or{
			squirrel.Eq{prefix + "participant_bin_1": filter.FilterBINs[0]},
			squirrel.Eq{prefix + "participant_bin_2": filter.FilterBINs[0]},
		})
	} else if len(filter.FilterBINs) == binFilterCountTwo {
		// 2 BINs: show pairs where BOTH participants match exactly these 2 BINs
		qb = qb.Where(squirrel.And{
			squirrel.Eq{prefix + "participant_bin_1": filter.FilterBINs},
			squirrel.Eq{prefix + "participant_bin_2": filter.FilterBINs},
		})
	}
	// Note: 3-4 BINs require a different query approach (joining tender_participants)

	searchConditions := r.buildSearchConditions(filter.SearchText, prefix)
	if len(searchConditions) > 0 {
		qb = qb.Where(searchConditions)
	}

	return qb
}

func (r *Repository) buildSearchConditions(
	searchText export.SortOption,
	prefix string,
) squirrel.Or {
	if searchText.IsEmpty() {
		return nil
	}

	var conditions squirrel.Or
	if searchText.Customer != "" {
		conditions = append(conditions,
			squirrel.ILike{prefix + "participant_bin_1": "%" + searchText.Customer + "%"},
			squirrel.ILike{prefix + "participant_bin_2": "%" + searchText.Customer + "%"},
		)
	}
	if searchText.Supplier != "" {
		conditions = append(conditions,
			squirrel.ILike{prefix + "participant_bin_1": "%" + searchText.Supplier + "%"},
			squirrel.ILike{prefix + "participant_bin_2": "%" + searchText.Supplier + "%"},
		)
	}
	if searchText.ID != "" {
		conditions = append(conditions,
			squirrel.Expr(fmt.Sprintf("CAST(%sid AS TEXT) ILIKE ?", prefix), searchText.ID+"%"))
	}
	return conditions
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
// The table is selected based on filter.ParticipantCount (2, 3, or 4).
func (r *Repository) GetTotalCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "Repository.GetTotalCount"

	participantCount := filter.ParticipantCount
	if participantCount == 0 {
		participantCount = participantCountDefault
	}

	var tableName string
	switch participantCount {
	case participantCountTriple:
		tableName = "partnerships.joint_bidders_3_years"
	case participantCountQuad:
		tableName = "partnerships.joint_bidders_4_years"
	default:
		tableName = "partnerships.joint_bidders_2_years"
	}

	queryBuilder := r.sb.Select("COUNT(*)").From(tableName)
	queryBuilder = r.applyFiltersForTable(queryBuilder, filter, false, participantCount)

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

// getJointTenderCount returns the count of tenders where all BINs participated together.
func (r *Repository) getJointTenderCount(
	ctx context.Context,
	bins []string,
	year int32,
) (int, error) {
	var jointCount int
	if year != 0 {
		query := `
			SELECT COUNT(*) FROM (
				SELECT tp.trd_buy_id FROM tender_participants tp
				JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
				WHERE tp.supplier_bin = ANY($1) AND c.fin_year = $3
				GROUP BY tp.trd_buy_id HAVING COUNT(DISTINCT tp.supplier_bin) = $2
			) joint_tenders`
		if err := r.pool.QueryRow(ctx, query, bins, len(bins), year).Scan(&jointCount); err != nil {
			return 0, err
		}
	} else {
		query := `
			SELECT COUNT(*) FROM (
				SELECT trd_buy_id FROM tender_participants
				WHERE supplier_bin = ANY($1)
				GROUP BY trd_buy_id HAVING COUNT(DISTINCT supplier_bin) = $2
			) joint_tenders`
		if err := r.pool.QueryRow(ctx, query, bins, len(bins)).Scan(&jointCount); err != nil {
			return 0, err
		}
	}
	return jointCount, nil
}

// getParticipantTotals returns total tender count for each BIN.
func (r *Repository) getParticipantTotals(
	ctx context.Context,
	bins []string,
	year int32,
) (map[string]int, error) {
	var rows pgx.Rows
	var err error
	if year != 0 {
		query := `
			SELECT tp.supplier_bin, COUNT(DISTINCT tp.trd_buy_id) as total
			FROM tender_participants tp JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
			WHERE tp.supplier_bin = ANY($1) AND c.fin_year = $2 GROUP BY tp.supplier_bin`
		rows, err = r.pool.Query(ctx, query, bins, year)
	} else {
		query := `
			SELECT supplier_bin, COUNT(DISTINCT trd_buy_id) as total
			FROM tender_participants WHERE supplier_bin = ANY($1) GROUP BY supplier_bin`
		rows, err = r.pool.Query(ctx, query, bins)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	totals := make(map[string]int)
	for rows.Next() {
		var bin string
		var total int
		if scanErr := rows.Scan(&bin, &total); scanErr != nil {
			return nil, scanErr
		}
		totals[bin] = total
	}
	return totals, nil
}

// buildMultiBINResult constructs FrequentCobidder from joint participation data.
func buildMultiBINResult(
	bins []string,
	jointCount int,
	totals map[string]int,
) analysis.FrequentCobidder {
	result := analysis.FrequentCobidder{
		ParticipantBIN1: bins[0], ParticipantBIN2: bins[1],
		JointTenderCount: jointCount, Participant1Total: totals[bins[0]], Participant2Total: totals[bins[1]], Status: 1,
	}
	if result.Participant1Total > 0 {
		result.Participant1Percentage = float64(
			jointCount,
		) / float64(
			result.Participant1Total,
		) * percentageMultiply
	}
	if result.Participant2Total > 0 {
		result.Participant2Percentage = float64(
			jointCount,
		) / float64(
			result.Participant2Total,
		) * percentageMultiply
	}
	if len(bins) >= binFilterCountThree {
		result.ParticipantBIN3 = &bins[2]
		total3 := totals[bins[2]]
		result.Participant3Total = &total3
		if total3 > 0 {
			pct3 := float64(jointCount) / float64(total3) * percentageMultiply
			result.Participant3Percentage = &pct3
		}
	}
	if len(bins) == binFilterCountFour {
		result.ParticipantBIN4 = &bins[3]
		total4 := totals[bins[3]]
		result.Participant4Total = &total4
		if total4 > 0 {
			pct4 := float64(jointCount) / float64(total4) * percentageMultiply
			result.Participant4Percentage = &pct4
		}
	}
	return result
}

// GetMultiBINJointParticipation finds joint tender participation for 3-4 BINs.
// If filter.Year is set, only considers tenders from that year.
func (r *Repository) GetMultiBINJointParticipation(
	ctx context.Context, bins []string, filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, error) {
	const op = "Repository.GetMultiBINJointParticipation"
	if len(bins) < binFilterCountThree || len(bins) > binFilterCountFour {
		return nil, fmt.Errorf("%s: expected 3-4 BINs, got %d", op, len(bins))
	}

	jointCount, err := r.getJointTenderCount(ctx, bins, filter.Year)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get joint count: %w", op, err)
	}
	if jointCount == 0 {
		return []analysis.FrequentCobidder{}, nil
	}

	totals, err := r.getParticipantTotals(ctx, bins, filter.Year)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get totals: %w", op, err)
	}

	return []analysis.FrequentCobidder{buildMultiBINResult(bins, jointCount, totals)}, nil
}

// GetMultiBINTotalCount returns the total count for multi-BIN filter (always 0 or 1).
// If filter.Year is set, only counts tenders from that year.
func (r *Repository) GetMultiBINTotalCount(
	ctx context.Context,
	bins []string,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "Repository.GetMultiBINTotalCount"

	var query string
	var count int64
	var err error

	if filter.Year != 0 {
		query = `
			SELECT COUNT(*) FROM (
				SELECT tp.trd_buy_id
				FROM tender_participants tp
				JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
				WHERE tp.supplier_bin = ANY($1) AND c.fin_year = $3
				GROUP BY tp.trd_buy_id
				HAVING COUNT(DISTINCT tp.supplier_bin) = $2
			) joint_tenders
		`
		err = r.pool.QueryRow(ctx, query, bins, len(bins), filter.Year).Scan(&count)
	} else {
		query = `
			SELECT COUNT(*) FROM (
				SELECT trd_buy_id
				FROM tender_participants
				WHERE supplier_bin = ANY($1)
				GROUP BY trd_buy_id
				HAVING COUNT(DISTINCT supplier_bin) = $2
			) joint_tenders
		`
		err = r.pool.QueryRow(ctx, query, bins, len(bins)).Scan(&count)
	}

	if err != nil {
		return 0, fmt.Errorf("%s: failed to get count: %w", op, err)
	}

	// Return 1 if there are any joint tenders, 0 otherwise
	if count > 0 {
		return 1, nil
	}
	return 0, nil
}

// GetAvailableYears returns the list of years with available frequent co-bidders data.
func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "Repository.GetAvailableYears"

	const query = "SELECT DISTINCT year FROM partnerships.joint_bidders_2_years ORDER BY year DESC"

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

// buildSelectQuery3 builds select query for triples (partnerships.joint_bidders_3_years).
func (r *Repository) buildSelectQuery3(filter export.GetIndicatorFilter) squirrel.SelectBuilder {
	queryBuilder := r.sb.Select(
		"fc.id", "fc.participant_bin_1", "fc.participant_bin_2", "fc.participant_bin_3",
		"fc.joint_tender_count",
		"fc.participant_1_total", "fc.participant_2_total", "fc.participant_3_total",
		"fc.participant_1_percentage", "fc.participant_2_percentage", "fc.participant_3_percentage",
		"fc.max_percentage", "fc.region_id", "fc.year",
		"fc.status", "COALESCE(fc.reason, '')", "fc.assigned_to", "u.name AS assigned_to_name",
		"fc.hidden",
	).From("partnerships.joint_bidders_3_years fc").
		LeftJoin("users u ON fc.assigned_to = u.username")

	queryBuilder = r.applyFiltersForTable(queryBuilder, filter, true, participantCountTriple)
	queryBuilder = r.applyPagination(queryBuilder, filter)

	return queryBuilder
}

// buildSelectQuery4 builds select query for quadruples (partnerships.joint_bidders_4_years).
func (r *Repository) buildSelectQuery4(filter export.GetIndicatorFilter) squirrel.SelectBuilder {
	queryBuilder := r.sb.Select(
		"fc.id",
		"fc.participant_bin_1",
		"fc.participant_bin_2",
		"fc.participant_bin_3",
		"fc.participant_bin_4",
		"fc.joint_tender_count",
		"fc.participant_1_total",
		"fc.participant_2_total",
		"fc.participant_3_total",
		"fc.participant_4_total",
		"fc.participant_1_percentage",
		"fc.participant_2_percentage",
		"fc.participant_3_percentage",
		"fc.participant_4_percentage",
		"fc.max_percentage",
		"fc.region_id",
		"fc.year",
		"fc.status",
		"COALESCE(fc.reason, '')",
		"fc.assigned_to",
		"u.name AS assigned_to_name",
		"fc.hidden",
	).From("partnerships.joint_bidders_4_years fc").
		LeftJoin("users u ON fc.assigned_to = u.username")

	queryBuilder = r.applyFiltersForTable(queryBuilder, filter, true, participantCountQuad)
	queryBuilder = r.applyPagination(queryBuilder, filter)

	return queryBuilder
}

// applyFiltersForTable applies filters with support for different participant counts.
func (r *Repository) applyFiltersForTable(
	qb squirrel.SelectBuilder,
	filter export.GetIndicatorFilter,
	withAlias bool,
	participantCount int32,
) squirrel.SelectBuilder {
	prefix := ""
	if withAlias {
		prefix = "fc."
	}

	if filter.Status > 0 {
		qb = qb.Where(squirrel.Eq{prefix + "status": filter.Status})
	}
	if !filter.Hidden {
		qb = qb.Where(squirrel.Eq{prefix + "hidden": false})
	}
	if len(filter.Regions) > 0 {
		qb = qb.Where(squirrel.Eq{prefix + "region_id": filter.Regions})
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

	searchConditions := r.buildSearchConditionsForTable(filter.SearchText, prefix, participantCount)
	if len(searchConditions) > 0 {
		qb = qb.Where(searchConditions)
	}

	return qb
}

// buildSearchConditionsForTable builds search conditions for different participant counts.
func (r *Repository) buildSearchConditionsForTable(
	searchText export.SortOption,
	prefix string,
	participantCount int32,
) squirrel.Or {
	if searchText.IsEmpty() {
		return nil
	}

	var conditions squirrel.Or
	if searchText.Customer != "" {
		conditions = append(conditions,
			squirrel.ILike{prefix + "participant_bin_1": "%" + searchText.Customer + "%"},
			squirrel.ILike{prefix + "participant_bin_2": "%" + searchText.Customer + "%"},
		)
		if participantCount >= participantCountTriple {
			conditions = append(conditions,
				squirrel.ILike{prefix + "participant_bin_3": "%" + searchText.Customer + "%"},
			)
		}
		if participantCount >= participantCountQuad {
			conditions = append(conditions,
				squirrel.ILike{prefix + "participant_bin_4": "%" + searchText.Customer + "%"},
			)
		}
	}
	if searchText.Supplier != "" {
		conditions = append(conditions,
			squirrel.ILike{prefix + "participant_bin_1": "%" + searchText.Supplier + "%"},
			squirrel.ILike{prefix + "participant_bin_2": "%" + searchText.Supplier + "%"},
		)
		if participantCount >= participantCountTriple {
			conditions = append(conditions,
				squirrel.ILike{prefix + "participant_bin_3": "%" + searchText.Supplier + "%"},
			)
		}
		if participantCount >= participantCountQuad {
			conditions = append(conditions,
				squirrel.ILike{prefix + "participant_bin_4": "%" + searchText.Supplier + "%"},
			)
		}
	}
	if searchText.ID != "" {
		conditions = append(conditions,
			squirrel.Expr(fmt.Sprintf("CAST(%sid AS TEXT) ILIKE ?", prefix), searchText.ID+"%"))
	}
	return conditions
}

// scanCobidders3 scans rows from partnerships.joint_bidders_3_years table.
func (r *Repository) scanCobidders3(
	rows pgx.Rows,
	op string,
) ([]analysis.FrequentCobidder, error) {
	var cobidders []analysis.FrequentCobidder
	for rows.Next() {
		var c analysis.FrequentCobidder
		var reason string
		var bin3 string
		var total3, pct3 int
		var pct3Float float64
		if scanErr := rows.Scan(
			&c.ID, &c.ParticipantBIN1, &c.ParticipantBIN2, &bin3,
			&c.JointTenderCount,
			&c.Participant1Total, &c.Participant2Total, &total3,
			&c.Participant1Percentage, &c.Participant2Percentage, &pct3Float,
			&c.MaxPercentage, &c.RegionID, &c.Year,
			&c.Status, &reason, &c.AssignedTo, &c.AssignedToName,
			&c.Hidden,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: failed to scan row: %w", op, scanErr)
		}
		if reason != "" {
			c.Reason = &reason
		}
		c.ParticipantBIN3 = &bin3
		c.Participant3Total = &total3
		c.Participant3Percentage = &pct3Float
		_ = pct3 // Unused, we use pct3Float
		cobidders = append(cobidders, c)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: error iterating rows: %w", op, rowsErr)
	}
	return cobidders, nil
}

// scanCobidders4 scans rows from partnerships.joint_bidders_4_years table.
func (r *Repository) scanCobidders4(
	rows pgx.Rows,
	op string,
) ([]analysis.FrequentCobidder, error) {
	var cobidders []analysis.FrequentCobidder
	for rows.Next() {
		var c analysis.FrequentCobidder
		var reason string
		var bin3, bin4 string
		var total3, total4 int
		var pct3Float, pct4Float float64
		if scanErr := rows.Scan(
			&c.ID, &c.ParticipantBIN1, &c.ParticipantBIN2, &bin3, &bin4,
			&c.JointTenderCount,
			&c.Participant1Total, &c.Participant2Total, &total3, &total4,
			&c.Participant1Percentage, &c.Participant2Percentage, &pct3Float, &pct4Float,
			&c.MaxPercentage, &c.RegionID, &c.Year,
			&c.Status, &reason, &c.AssignedTo, &c.AssignedToName,
			&c.Hidden,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: failed to scan row: %w", op, scanErr)
		}
		if reason != "" {
			c.Reason = &reason
		}
		c.ParticipantBIN3 = &bin3
		c.Participant3Total = &total3
		c.Participant3Percentage = &pct3Float
		c.ParticipantBIN4 = &bin4
		c.Participant4Total = &total4
		c.Participant4Percentage = &pct4Float
		cobidders = append(cobidders, c)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: error iterating rows: %w", op, rowsErr)
	}
	return cobidders, nil
}
