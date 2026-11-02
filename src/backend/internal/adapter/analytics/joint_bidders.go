package analytics

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	jointBiddersPairsTable   = "joint_bidders_pairs"
	jointBiddersTriplesTable = "joint_bidders_triples"
)

// JointBiddersReads serves the joint-bidders indicator's reads from the
// published analytics build. The contracts of a group's joint tenders are facts:
// see FactReads.GetJointBidderContracts.
type JointBiddersReads struct {
	client *Client
}

// JointBiddersReads returns the indicator's read adapter.
func (c *Client) JointBiddersReads() *JointBiddersReads {
	return &JointBiddersReads{client: c}
}

// jointBiddersGroup is the table of groups of one size.
type jointBiddersGroup struct {
	table string
	size  int
}

// jointBiddersGroupOf returns the table a participant count reads: pairs by
// default, triples for three. Any other count matches nothing, as in
// PostgreSQL, where it reads pairs under a condition no pair meets
// (participant_count = 0 OR participant_count = 2). That holds for the list
// and the Excel export alike: a request for groups of four has always been
// an empty list and an empty workbook. Groups of four exist only as the
// frozen PostgreSQL counts of the home page (GetHighRiskCobiddersByYear).
func jointBiddersGroupOf(participantCount int32) (jointBiddersGroup, bool) {
	switch participantCount {
	case 0, analysis.ParticipantCountPairs:
		return jointBiddersGroup{table: jointBiddersPairsTable, size: 2}, true
	case analysis.ParticipantCountTriples:
		return jointBiddersGroup{table: jointBiddersTriplesTable, size: 3}, true
	default:
		return jointBiddersGroup{}, false
	}
}

// List returns one page of groups, or every matching group when the filter
// asks for all of them, with the number of groups matching the filter.
// Percentages are between 0 and 100.
func (r *JointBiddersReads) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, int64, error) {
	group, ok := jointBiddersGroupOf(filter.ParticipantCount)
	if !ok {
		return []analysis.FrequentCobidder{}, 0, nil
	}
	scope := scopeOf(filter.Regions)
	where := group.clauses(filter)

	if filter.IsFetchAll {
		// Every row is read, so their number is the count.
		cobidders := []analysis.FrequentCobidder{}
		err := r.client.export(ctx, &analyticsv1.ExportRequest{
			Table: group.table, Scope: scope, Where: where, OrderBy: jointBiddersExportOrder(),
		}, func(row record) error {
			cobidders = append(cobidders, group.cobidder(row))
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
		return cobidders, int64(len(cobidders)), nil
	}

	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   group.table,
		Scope:   scope,
		Where:   where,
		OrderBy: group.order(filter.SortCriteria),
		Page:    &analyticsv1.Page{Limit: uint32(max(filter.Limit, 0)), Offset: uint64(max(filter.Offset, 0))},
	})
	if err != nil {
		return nil, 0, err
	}
	page, err := r.client.query(ctx, &analyticsv1.QueryRequest{
		Table: group.table, Scope: scope, Where: where, Page: &analyticsv1.Page{}, WithTotal: true,
	})
	if err != nil {
		return nil, 0, err
	}
	return group.cobidders(rows), int64(page.total), nil
}

// ListExportBatch returns up to limit groups that follow the group afterID in
// the export order: highest share first, then identifier. An afterID of 0
// starts at the beginning; an afterID that is not in the table returns
// nothing, as in PostgreSQL.
func (r *JointBiddersReads) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.FrequentCobidder, error) {
	group, ok := jointBiddersGroupOf(filter.ParticipantCount)
	if !ok {
		return []analysis.FrequentCobidder{}, nil
	}
	where := group.clauses(filter)
	if afterID != 0 {
		after, found, err := r.client.jointBiddersMaxPercentage(ctx, group.table, afterID)
		if err != nil {
			return nil, err
		}
		if !found {
			return []analysis.FrequentCobidder{}, nil
		}
		// (share < after) OR (share = after AND id > afterID), as clauses
		// that must all hold.
		share := numberValues(after)
		where = append(where,
			anyOf(condition("max_percentage", analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, share...)),
			anyOf(
				condition("max_percentage", analyticsv1.Operator_OPERATOR_LESS, share...),
				condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{afterID})...),
			),
		)
	}
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   group.table,
		Scope:   scopeOf(filter.Regions),
		Where:   where,
		OrderBy: jointBiddersExportOrder(),
		Page:    &analyticsv1.Page{Limit: uint32(max(limit, 0))},
	})
	if err != nil {
		return nil, err
	}
	return group.cobidders(rows), nil
}

// GetAvailableYears returns the years that have pairs or triples, newest
// first.
func (r *JointBiddersReads) GetAvailableYears(ctx context.Context) ([]int32, error) {
	var years []int32
	for _, table := range []string{jointBiddersPairsTable, jointBiddersTriplesTable} {
		rows, err := r.client.distinct(ctx, table, "year", true)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			years = append(years, int32(row.integer("year")))
		}
	}
	slices.Sort(years)
	slices.Reverse(years)
	return slices.Compact(years), nil
}

// GetLastUpdatedAt returns when the build serving the indicator was
// published, or nil when nothing has been published yet.
func (r *JointBiddersReads) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.client.publishedAt(ctx)
}

// jointBiddersMaxPercentage returns the share of the group with an
// identifier, wherever its region: PostgreSQL reads the export cursor
// without a region filter. Only the share is read, never returned.
func (c *Client) jointBiddersMaxPercentage(ctx context.Context, table string, id int64) (float64, bool, error) {
	page, err := c.query(ctx, &analyticsv1.QueryRequest{
		Table:   table,
		Scope:   allRegions(),
		Where:   []*analyticsv1.Clause{anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{id})...))},
		Columns: []string{"max_percentage"},
		Page:    &analyticsv1.Page{Limit: 1},
	})
	if err != nil {
		return 0, false, err
	}
	if len(page.records) == 0 {
		return 0, false, nil
	}
	return page.records[0].number("max_percentage"), true, nil
}

// bins are the BIN columns of the group's participants.
func (g jointBiddersGroup) bins() []string {
	columns := make([]string, 0, g.size)
	for position := 1; position <= g.size; position++ {
		columns = append(columns, "participant_bin_"+strconv.Itoa(position))
	}
	return columns
}

// clauses converts the filter. Regions are not conditions: they travel in
// the scope.
//
// The trade-method and tender filters match the evidence stored with each
// group, including groups of contracts without a date (month 0), which
// PostgreSQL's filters never matched.
func (g jointBiddersGroup) clauses(filter export.GetIndicatorFilter) []*analyticsv1.Clause {
	in, contains, startsWith := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS, analyticsv1.Operator_OPERATOR_STARTS_WITH
	var clauses []*analyticsv1.Clause

	years := filter.Years
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	if len(years) > 0 {
		clauses = append(clauses, anyOf(condition("year", in, integerValues(years)...)))
	}
	if len(filter.Months) > 0 {
		clauses = append(clauses, anyOf(condition("month", in, integerValues(filter.Months)...)))
	}
	if len(filter.TradeMethods) > 0 {
		clauses = append(clauses, anyOf(
			condition("trade_methods", analyticsv1.Operator_OPERATOR_HAS_ANY, textValues(filter.TradeMethods...)...)))
	}
	if filter.MinimumJointTenderCount != 0 {
		clauses = append(clauses, anyOf(condition("joint_tender_count", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL,
			integerValues([]int32{filter.MinimumJointTenderCount})...)))
	}
	// Every BIN asked for is one of the participants.
	for _, bin := range filter.FilterBINs {
		var alternatives []*analyticsv1.Condition
		for _, column := range g.bins() {
			alternatives = append(alternatives, condition(column, in, textValues(bin)...))
		}
		clauses = append(clauses, anyOf(alternatives...))
	}

	// Customer and supplier search alike match a part of any participant's
	// BIN or name; PostgreSQL does not trim them.
	search := filter.SearchText
	for _, text := range []string{
		jointBiddersFirst(search.Customer, search.CustomerBIN),
		jointBiddersFirst(search.Supplier, search.SupplierBIN),
	} {
		if text == "" {
			continue
		}
		var alternatives []*analyticsv1.Condition
		for position := 1; position <= g.size; position++ {
			suffix := strconv.Itoa(position)
			alternatives = append(alternatives,
				condition("participant_bin_"+suffix, contains, textValues(text)...),
				condition("participant_name_"+suffix, contains, textValues(text)...),
			)
		}
		clauses = append(clauses, anyOf(alternatives...))
	}

	// A number is an exact identifier. PostgreSQL matches other text as a
	// part of the identifier's digits, which only digits can be.
	if id := strings.TrimSpace(jointBiddersFirst(search.ID, search.ContractID)); id != "" {
		if value, err := strconv.ParseInt(id, 10, 64); err == nil {
			clauses = append(clauses, anyOf(condition("id", in, integerValues([]int64{value})...)))
		} else {
			clauses = append(clauses, anyOf(condition("id", startsWith, textValues(id)...)))
		}
	}

	// A joint tender is matched by a prefix of its announcement number or by
	// its identifier written exactly.
	if tender := strings.TrimSpace(search.TenderID); tender != "" {
		alternatives := []*analyticsv1.Condition{condition("joint_tender_numbers", startsWith, textValues(tender)...)}
		if value, err := strconv.ParseInt(tender, 10, 64); err == nil && strconv.FormatInt(value, 10) == tender {
			alternatives = append(alternatives,
				condition("joint_tender_ids", analyticsv1.Operator_OPERATOR_HAS_ANY, integerValues([]int64{value})...))
		}
		clauses = append(clauses, anyOf(alternatives...))
	}
	return clauses
}

// order converts the first sort criterion the table can sort by, highest
// share first by default, and breaks ties by identifier. The identifier is
// named because it is not the table's key.
func (g jointBiddersGroup) order(criteria []string) []*analyticsv1.Order {
	sortable := map[string]string{
		"id": "id", "joint_tender_count": "joint_tender_count", "max_percentage": "max_percentage",
		"region_id": "region_id", "year": "year",
	}
	for position := 1; position <= 3; position++ {
		total := "participant_" + strconv.Itoa(position) + "_total"
		percentage := "participant_" + strconv.Itoa(position) + "_percentage"
		// A pair has no third participant: like PostgreSQL, sorting by it
		// keeps the identifier order.
		sortable[total], sortable[percentage] = "", ""
		if position <= g.size {
			sortable[total], sortable[percentage] = total, percentage
		}
	}

	byID := order("id", false)
	field, ascending := sqlcutil.SelectSort(criteria, sortable)
	switch {
	case field == nil:
		return []*analyticsv1.Order{order("max_percentage", true), byID}
	case *field == "":
		return []*analyticsv1.Order{byID}
	case *field == "id":
		return []*analyticsv1.Order{order("id", !*ascending)}
	default:
		return []*analyticsv1.Order{order(*field, !*ascending), byID}
	}
}

// jointBiddersExportOrder is the order of complete lists and export batches.
func jointBiddersExportOrder() []*analyticsv1.Order {
	return []*analyticsv1.Order{order("max_percentage", true), order("id", false)}
}

func (g jointBiddersGroup) cobidders(rows []record) []analysis.FrequentCobidder {
	cobidders := make([]analysis.FrequentCobidder, 0, len(rows))
	for _, row := range rows {
		cobidders = append(cobidders, g.cobidder(row))
	}
	return cobidders
}

// cobidder maps one row. Participant companies are left for the service to
// fill from the company registry, as with PostgreSQL.
func (g jointBiddersGroup) cobidder(row record) analysis.FrequentCobidder {
	cobidder := analysis.FrequentCobidder{
		ID:                             row.integer("id"),
		ParticipantBIN1:                row.text("participant_bin_1"),
		ParticipantBIN2:                row.text("participant_bin_2"),
		JointTenderCount:               int(row.integer("joint_tender_count")),
		Participant1Total:              int(row.integer("participant_1_total")),
		Participant2Total:              int(row.integer("participant_2_total")),
		Participant1Percentage:         row.number("participant_1_percentage"),
		Participant2Percentage:         row.number("participant_2_percentage"),
		MaxPercentage:                  row.number("max_percentage"),
		RegionID:                       int32(row.integer("region_id")),
		Year:                           int32(row.integer("year")),
		Month:                          int32(row.integer("month")),
		CollusionDistinctWinnerCount:   jointBiddersInteger(row, "collusion_distinct_winner_count"),
		CollusionWinnerSwitchCount:     jointBiddersInteger(row, "collusion_winner_switch_count"),
		CollusionDistinctCustomerCount: jointBiddersInteger(row, "collusion_distinct_customer_count"),
		CollusionMarketTenderCount:     jointBiddersInteger(row, "collusion_market_tender_count"),
		CollusionMarketSupplierCount:   jointBiddersInteger(row, "collusion_market_supplier_count"),
	}
	if row.has("collusion_single_customer") {
		single := row.cell("collusion_single_customer").GetFlag()
		cobidder.CollusionSingleCustomer = &single
	}
	if row.has("collusion_market_enstru_family") {
		family := row.text("collusion_market_enstru_family")
		cobidder.CollusionMarketENSTRUFamily = &family
	}
	if g.size == 3 {
		bin := row.text("participant_bin_3")
		total := int(row.integer("participant_3_total"))
		percentage := row.number("participant_3_percentage")
		cobidder.ParticipantBIN3, cobidder.Participant3Total, cobidder.Participant3Percentage = &bin, &total, &percentage
	}
	return cobidder
}

// jointBiddersInteger returns an integer column, or nil when the row has no
// value for it.
func jointBiddersInteger(row record, column string) *int32 {
	if !row.has(column) {
		return nil
	}
	value := int32(row.integer(column))
	return &value
}

// jointBiddersFirst returns the first value that is not blank, untrimmed.
func jointBiddersFirst(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
