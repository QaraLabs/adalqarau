package analytics

import (
	"context"
	"errors"

	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// companyGraphPercent converts a share between 0 and 1 to a percentage.
const companyGraphPercent = 100

// errCompanyGraphYearRequired mirrors PostgreSQL, which reads one year only.
var errCompanyGraphYearRequired = errors.New("analytics: company graph: year is required")

// GetPartnershipGraphEdges returns the customer-supplier pairs of one year as
// edges, most contracts first: pairs with at least MinEdgeWeight contracts
// where either party's share reaches MinPercentage percent (any share when it
// is not positive), of the caller's regions, touching FocusBIN when it is set,
// and at most MaxEdges of them when it is positive. Shares are between 0 and
// 100.
func (r *HomeReads) GetPartnershipGraphEdges(
	ctx context.Context,
	filter homemodel.CompanyGraphFilter,
) ([]homemodel.CompanyGraphEdge, error) {
	if filter.Year == nil {
		return nil, errCompanyGraphYearRequired
	}
	where := []*analyticsv1.Clause{
		yearIs("year", *filter.Year),
		anyOf(condition("count", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, integerValues([]int32{filter.MinEdgeWeight})...)),
	}
	if filter.MinPercentage > 0 {
		// The table stores shares between 0 and 1.
		share := numberValues(filter.MinPercentage / companyGraphPercent)
		where = append(where, anyOf(
			condition("customer_percentage", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, share...),
			condition("supplier_percentage", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, share...),
		))
	}
	if filter.FocusBIN != "" {
		where = append(where, anyOf(
			condition("customer_bin", analyticsv1.Operator_OPERATOR_IN, textValues(filter.FocusBIN)...),
			condition("supplier_bin", analyticsv1.Operator_OPERATOR_IN, textValues(filter.FocusBIN)...),
		))
	}
	return r.companyGraphEdges(ctx, filter, partnershipIntensityTable, where, "count", []string{
		"id", "customer_bin", "supplier_bin", "count", "customer_percentage", "supplier_percentage", "region_id",
	}, func(row record) homemodel.CompanyGraphEdge {
		return homemodel.CompanyGraphEdge{
			SourceBIN: row.text("customer_bin"), TargetBIN: row.text("supplier_bin"), Count: row.integer("count"),
			CustomerPercentage: row.number("customer_percentage") * companyGraphPercent,
			SupplierPercentage: row.number("supplier_percentage") * companyGraphPercent,
			RegionID:           int32(row.integer("region_id")), IndicatorID: row.integer("id"),
		}
	})
}

// GetJointBiddersGraphEdges returns the pairs of joint bidders of one year as
// edges, most joint tenders first, under the same rules as the partnership
// edges; a pair's share is its largest, between 0 and 100, and stands for
// both ends.
func (r *HomeReads) GetJointBiddersGraphEdges(
	ctx context.Context,
	filter homemodel.CompanyGraphFilter,
) ([]homemodel.CompanyGraphEdge, error) {
	if filter.Year == nil {
		return nil, errCompanyGraphYearRequired
	}
	where := []*analyticsv1.Clause{
		yearIs("year", *filter.Year),
		anyOf(condition("joint_tender_count", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, integerValues([]int32{filter.MinEdgeWeight})...)),
	}
	if filter.MinPercentage > 0 {
		where = append(where, anyOf(
			condition("max_percentage", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, numberValues(filter.MinPercentage)...)))
	}
	if filter.FocusBIN != "" {
		where = append(where, anyOf(
			condition("participant_bin_1", analyticsv1.Operator_OPERATOR_IN, textValues(filter.FocusBIN)...),
			condition("participant_bin_2", analyticsv1.Operator_OPERATOR_IN, textValues(filter.FocusBIN)...),
		))
	}
	return r.companyGraphEdges(ctx, filter, jointBiddersPairsTable, where, "joint_tender_count", []string{
		"id", "participant_bin_1", "participant_bin_2", "joint_tender_count", "max_percentage", "region_id",
	}, func(row record) homemodel.CompanyGraphEdge {
		share := row.number("max_percentage")
		return homemodel.CompanyGraphEdge{
			SourceBIN: row.text("participant_bin_1"), TargetBIN: row.text("participant_bin_2"),
			Count: row.integer("joint_tender_count"), CustomerPercentage: share, SupplierPercentage: share,
			RegionID: int32(row.integer("region_id")), IndicatorID: row.integer("id"),
		}
	})
}

// companyGraphEdges reads the edges of a table, heaviest first, and only the
// columns an edge needs: the joint-bidder rows also carry large lists of
// tenders and trade methods. Regions travel in the scope: an empty set reads
// every region, as in PostgreSQL.
func (r *HomeReads) companyGraphEdges(
	ctx context.Context,
	filter homemodel.CompanyGraphFilter,
	table string,
	where []*analyticsv1.Clause,
	weight string,
	columns []string,
	edge func(record) homemodel.CompanyGraphEdge,
) ([]homemodel.CompanyGraphEdge, error) {
	scope, orderBy := scopeOf(filter.Regions), []*analyticsv1.Order{order(weight, true)}
	edges := []homemodel.CompanyGraphEdge{}
	if filter.MaxEdges <= 0 {
		err := r.client.export(ctx, &analyticsv1.ExportRequest{Table: table, Scope: scope, Where: where, OrderBy: orderBy, Columns: columns},
			func(row record) error {
				edges = append(edges, edge(row))
				return nil
			})
		return edges, err
	}
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table: table, Scope: scope, Where: where, OrderBy: orderBy, Columns: columns,
		Page: &analyticsv1.Page{Limit: uint32(filter.MaxEdges)},
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		edges = append(edges, edge(row))
	}
	return edges, nil
}
