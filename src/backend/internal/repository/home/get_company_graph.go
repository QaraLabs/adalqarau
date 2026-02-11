package home

import (
	"context"

	sq "github.com/Masterminds/squirrel"

	"github.com/DACA-Project/daca/src/backend/internal/model/common"
	"github.com/DACA-Project/daca/src/backend/internal/model/region"
)

// CompanyGraphEdge represents a single edge in the company graph.
type CompanyGraphEdge struct {
	SourceBIN          string
	TargetBIN          string
	Count              int64
	CustomerPercentage float64
	SupplierPercentage float64
	MaxPercentage      float64
	RegionID           int32
	Status             int32
	IndicatorID        int64
}

// CompanyGraphFilter contains filter parameters for graph queries.
type CompanyGraphFilter struct {
	Year           *int32
	Regions        region.Regions
	MinEdgeWeight  int32
	MinPercentage  float64
	MaxEdges       int32
	FocusBINs      []string
	ParticipantCnt int32
}

// percentageDivisor converts user-facing percentages (0-100) to DB fractions (0-1).
const percentageDivisor = 100.0

// GetPartnershipGraphEdges returns partnership intensity edges for graph visualization.
// Partnership percentages are stored as fractions (0-1) in DB; we convert to 0-100 on output.
func (r *Repository) GetPartnershipGraphEdges(
	ctx context.Context,
	filter CompanyGraphFilter,
) ([]CompanyGraphEdge, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	var edges []CompanyGraphEdge
	var err error
	if filter.Year != nil {
		edges, err = r.getPartnershipGraphEdgesByYear(ctx, psql, filter)
	} else {
		edges, err = r.getPartnershipGraphEdgesAllYears(ctx, psql, filter)
	}
	if err != nil {
		return nil, err
	}

	// Convert fractions (0-1) stored in DB to percentages (0-100)
	for i := range edges {
		edges[i].CustomerPercentage *= percentageDivisor
		edges[i].SupplierPercentage *= percentageDivisor
	}

	return edges, nil
}

// getPartnershipGraphEdgesByYear queries a single year from partnership_intensity_years.
func (r *Repository) getPartnershipGraphEdgesByYear(
	ctx context.Context,
	psql sq.StatementBuilderType,
	filter CompanyGraphFilter,
) ([]CompanyGraphEdge, error) {
	query := psql.Select(
		"customer_bin", "supplier_bin", "count",
		"COALESCE(customer_percentage, 0)", "COALESCE(supplier_percentage, 0)",
		"region_id", "COALESCE(status, 0)", "id",
	).
		From("partnerships.partnership_intensity_years").
		Where(sq.Eq{"year": *filter.Year}).
		Where(sq.Eq{"hidden": false}).
		Where(sq.GtOrEq{"count": filter.MinEdgeWeight}).
		OrderBy("count DESC")

	if filter.MinPercentage > 0 {
		query = query.Where(
			"GREATEST(COALESCE(customer_percentage, 0), COALESCE(supplier_percentage, 0)) >= ?",
			filter.MinPercentage/percentageDivisor,
		)
	}

	query = applyGraphRegionFilter(query, filter.Regions)
	query = applyGraphFocusBINsFilter(query, filter.FocusBINs, "customer_bin", "supplier_bin")

	if filter.MaxEdges > 0 {
		query = query.Limit(uint64(filter.MaxEdges))
	}

	return r.scanGraphEdges(ctx, query)
}

// getPartnershipGraphEdgesAllYears aggregates across all years.
func (r *Repository) getPartnershipGraphEdgesAllYears(
	ctx context.Context,
	psql sq.StatementBuilderType,
	filter CompanyGraphFilter,
) ([]CompanyGraphEdge, error) {
	query := psql.Select(
		"customer_bin", "supplier_bin",
		"SUM(count) as total_count",
		"AVG(COALESCE(customer_percentage, 0)) as avg_customer_percentage",
		"AVG(COALESCE(supplier_percentage, 0)) as avg_supplier_percentage",
		"MAX(region_id) as region_id",
		"COALESCE(MAX(status), 0) as status",
		"MIN(id) as id",
	).
		From("partnerships.partnership_intensity_years").
		Where(sq.Eq{"hidden": false}).
		GroupBy("customer_bin", "supplier_bin").
		Having(sq.GtOrEq{"SUM(count)": filter.MinEdgeWeight}).
		OrderBy("total_count DESC")

	if filter.MinPercentage > 0 {
		query = query.Having(
			"GREATEST(AVG(COALESCE(customer_percentage, 0)), AVG(COALESCE(supplier_percentage, 0))) >= ?",
			filter.MinPercentage/percentageDivisor,
		)
	}

	query = applyGraphRegionFilter(query, filter.Regions)
	query = applyGraphFocusBINsFilter(query, filter.FocusBINs, "customer_bin", "supplier_bin")

	if filter.MaxEdges > 0 {
		query = query.Limit(uint64(filter.MaxEdges))
	}

	return r.scanGraphEdges(ctx, query)
}

// GetJointBiddersGraphEdges returns joint bidders edges for graph visualization.
func (r *Repository) GetJointBiddersGraphEdges(
	ctx context.Context,
	filter CompanyGraphFilter,
) ([]CompanyGraphEdge, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	participantCount := filter.ParticipantCnt
	if participantCount == 0 {
		participantCount = common.ParticipantCountPairs
	}

	tableName := "partnerships.joint_bidders_2_years"
	switch participantCount {
	case common.ParticipantCountTriples:
		tableName = "partnerships.joint_bidders_3_years"
	case common.ParticipantCountQuadruples:
		tableName = "partnerships.joint_bidders_4_years"
	}

	if filter.Year != nil {
		return r.getJointBiddersGraphEdgesByYear(ctx, psql, tableName, filter)
	}
	return r.getJointBiddersGraphEdgesAllYears(ctx, psql, tableName, filter)
}

// getJointBiddersGraphEdgesByYear queries a single year from joint_bidders tables.
func (r *Repository) getJointBiddersGraphEdgesByYear(
	ctx context.Context,
	psql sq.StatementBuilderType,
	tableName string,
	filter CompanyGraphFilter,
) ([]CompanyGraphEdge, error) {
	query := psql.Select(
		"participant_bin_1", "participant_bin_2",
		"joint_tender_count",
		"COALESCE(max_percentage, 0)",
		"COALESCE(max_percentage, 0)",
		"region_id", "0 as status", "id",
	).
		From(tableName).
		Where(sq.Eq{"year": *filter.Year}).
		Where(sq.Eq{"hidden": false}).
		Where(sq.GtOrEq{"joint_tender_count": filter.MinEdgeWeight}).
		OrderBy("joint_tender_count DESC")

	if filter.MinPercentage > 0 {
		query = query.Where(sq.GtOrEq{"max_percentage": filter.MinPercentage})
	}

	query = applyGraphRegionFilter(query, filter.Regions)
	query = applyGraphFocusBINsFilter(
		query,
		filter.FocusBINs,
		"participant_bin_1",
		"participant_bin_2",
	)

	if filter.MaxEdges > 0 {
		query = query.Limit(uint64(filter.MaxEdges))
	}

	return r.scanGraphEdges(ctx, query)
}

// getJointBiddersGraphEdgesAllYears aggregates across all years.
func (r *Repository) getJointBiddersGraphEdgesAllYears(
	ctx context.Context,
	psql sq.StatementBuilderType,
	tableName string,
	filter CompanyGraphFilter,
) ([]CompanyGraphEdge, error) {
	query := psql.Select(
		"participant_bin_1", "participant_bin_2",
		"SUM(joint_tender_count) as total_count",
		"AVG(COALESCE(max_percentage, 0)) as avg_max_percentage",
		"AVG(COALESCE(max_percentage, 0)) as avg_max_percentage2",
		"MAX(region_id) as region_id",
		"0 as status",
		"MIN(id) as id",
	).
		From(tableName).
		Where(sq.Eq{"hidden": false}).
		GroupBy("participant_bin_1", "participant_bin_2").
		Having(sq.GtOrEq{"SUM(joint_tender_count)": filter.MinEdgeWeight}).
		OrderBy("total_count DESC")

	if filter.MinPercentage > 0 {
		query = query.Having(sq.GtOrEq{"AVG(max_percentage)": filter.MinPercentage})
	}

	query = applyGraphRegionFilter(query, filter.Regions)
	query = applyGraphFocusBINsFilter(
		query,
		filter.FocusBINs,
		"participant_bin_1",
		"participant_bin_2",
	)

	if filter.MaxEdges > 0 {
		query = query.Limit(uint64(filter.MaxEdges))
	}

	return r.scanGraphEdges(ctx, query)
}

// GetCompanyNames returns a map of BIN to company name for the given BINs.
func (r *Repository) GetCompanyNames(
	ctx context.Context,
	bins []string,
) (map[string]string, error) {
	if len(bins) == 0 {
		return map[string]string{}, nil
	}

	const rawSQL = "SELECT DISTINCT ON (bin) bin, COALESCE(name_ru, '') FROM company WHERE bin = ANY($1)"

	rows, err := r.pool.Query(ctx, rawSQL, bins)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	names := make(map[string]string, len(bins))
	for rows.Next() {
		var bin, name string
		if scanErr := rows.Scan(&bin, &name); scanErr != nil {
			return nil, scanErr
		}
		names[bin] = name
	}

	return names, nil
}

// scanGraphEdges scans rows from a squirrel query into CompanyGraphEdge slice.
func (r *Repository) scanGraphEdges(
	ctx context.Context,
	query sq.SelectBuilder,
) ([]CompanyGraphEdge, error) {
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var edges []CompanyGraphEdge
	for rows.Next() {
		var e CompanyGraphEdge
		if scanErr := rows.Scan(
			&e.SourceBIN, &e.TargetBIN, &e.Count,
			&e.CustomerPercentage, &e.SupplierPercentage,
			&e.RegionID, &e.Status, &e.IndicatorID,
		); scanErr != nil {
			return nil, scanErr
		}
		edges = append(edges, e)
	}

	return edges, nil
}

// applyGraphRegionFilter adds region filtering to the query.
func applyGraphRegionFilter(query sq.SelectBuilder, regions region.Regions) sq.SelectBuilder {
	if len(regions) > 0 {
		regionIDs := regions.ToInt32s()
		query = query.Where(sq.Eq{"region_id": regionIDs})
	}
	return query
}

// applyGraphFocusBINsFilter adds ego network filtering to the query.
func applyGraphFocusBINsFilter(
	query sq.SelectBuilder,
	focusBINs []string,
	col1, col2 string,
) sq.SelectBuilder {
	if len(focusBINs) > 0 {
		query = query.Where(sq.Or{
			sq.Eq{col1: focusBINs},
			sq.Eq{col2: focusBINs},
		})
	}
	return query
}
