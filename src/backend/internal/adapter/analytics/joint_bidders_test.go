package analytics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

func jointBiddersPairRow(id int64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"id":                                integerCell(id),
		"participant_bin_1":                 textCell("100"),
		"participant_bin_2":                 textCell("200"),
		"participant_name_1":                textCell("ТОО Альфа"),
		"participant_name_2":                textCell("ТОО Бета"),
		"year":                              integerCell(2025),
		"month":                             integerCell(3),
		"joint_tender_count":                integerCell(7),
		"participant_1_total":               integerCell(10),
		"participant_2_total":               integerCell(20),
		"participant_1_percentage":          numberCell(70),
		"participant_2_percentage":          numberCell(35),
		"max_percentage":                    numberCell(70),
		"region_id":                         integerCell(4),
		"collusion_distinct_winner_count":   integerCell(2),
		"collusion_winner_switch_count":     integerCell(5),
		"collusion_distinct_customer_count": integerCell(1),
		"collusion_single_customer":         {Kind: &analyticsv1.Cell_Flag{Flag: true}},
		"collusion_market_enstru_family":    textCell("1712"),
		"collusion_market_tender_count":     integerCell(40),
		"collusion_market_supplier_count":   integerCell(9),
	}
}

func jointBiddersTripleRow(id int64) map[string]*analyticsv1.Cell {
	row := jointBiddersPairRow(id)
	row["participant_bin_3"] = textCell("300")
	row["participant_name_3"] = textCell("ТОО Гамма")
	row["participant_3_total"] = integerCell(30)
	row["participant_3_percentage"] = numberCell(23.3)
	return row
}

func jointBiddersSorted(orderBy []*analyticsv1.Order) []string {
	var sorted []string
	for _, term := range orderBy {
		direction := " ASC"
		if term.GetDirection() == analyticsv1.SortDirection_SORT_DIRECTION_DESC {
			direction = " DESC"
		}
		sorted = append(sorted, term.GetColumn()+direction)
	}
	return sorted
}

func TestJointBiddersListReadsPairsPageAndCount(t *testing.T) {
	t.Parallel()
	missing := map[string]*analyticsv1.Cell{"id": integerCell(12), "participant_bin_1": textCell("101")}
	fake := &tablesFake{tables: map[string]tableRows{
		"joint_bidders_pairs": {jointBiddersPairRow(11), missing, jointBiddersPairRow(13)},
	}}
	reads := newTablesClient(t, fake).JointBiddersReads()

	cobidders, total, err := listWithCount(t.Context(), reads, export.GetIndicatorFilter{
		Limit: 2, Offset: 0,
		Regions: region.Regions{region.FromInt32(4), region.FromInt32(7)},
	})
	require.NoError(t, err)

	require.Len(t, fake.queries, 2, "the page, then the count")
	page, count := fake.queries[0], fake.queries[1]
	assert.Equal(t, "joint_bidders_pairs", page.GetTable())
	assert.Equal(t, []int32{4, 7}, page.GetScope().GetAllowed().GetRegionIds())
	assert.Empty(t, page.GetWhere())
	assert.Equal(t, []string{"max_percentage DESC", "id ASC"}, jointBiddersSorted(page.GetOrderBy()))
	assert.Equal(t, uint32(2), page.GetPage().GetLimit())
	assert.Equal(t, "joint_bidders_pairs", count.GetTable())
	assert.True(t, count.GetWithTotal())
	assert.Zero(t, count.GetPage().GetLimit())
	assert.Equal(t, page.GetScope().GetAllowed().GetRegionIds(), count.GetScope().GetAllowed().GetRegionIds())

	assert.Equal(t, int64(3), total)
	require.Len(t, cobidders, 2)
	single, family := true, "1712"
	assert.Equal(t, analysis.FrequentCobidder{
		ID: 11, ParticipantBIN1: "100", ParticipantBIN2: "200",
		JointTenderCount: 7, Participant1Total: 10, Participant2Total: 20,
		Participant1Percentage: 70, Participant2Percentage: 35, MaxPercentage: 70,
		RegionID: 4, Year: 2025, Month: 3,
		CollusionDistinctWinnerCount:   new(int32(2)),
		CollusionWinnerSwitchCount:     new(int32(5)),
		CollusionDistinctCustomerCount: new(int32(1)),
		CollusionSingleCustomer:        &single,
		CollusionMarketENSTRUFamily:    &family,
		CollusionMarketTenderCount:     new(int32(40)),
		CollusionMarketSupplierCount:   new(int32(9)),
	}, cobidders[0])
	// A pair outside any collusion group has no evidence, and no third
	// participant.
	assert.Equal(t, analysis.FrequentCobidder{ID: 12, ParticipantBIN1: "101"}, cobidders[1])
}

func TestJointBiddersListConvertsEveryFilterOnTriples(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{"joint_bidders_triples": {jointBiddersTripleRow(20), jointBiddersTripleRow(21)}}}
	reads := newTablesClient(t, fake).JointBiddersReads()

	cobidders, err := reads.List(t.Context(), export.GetIndicatorFilter{
		Limit: 5, Offset: 1,
		ParticipantCount:        3,
		Years:                   []int32{2025, 2024},
		Months:                  []int32{0, 12},
		TradeMethods:            []string{"Из одного источника"},
		MinimumJointTenderCount: 4,
		FilterBINs:              []string{"100", "300"},
		SortCriteria:            []string{"participant_3_total ASC"},
		SearchText: export.SortOption{
			Customer: " альфа", CustomerBIN: "ignored", SupplierBIN: "20",
			ID: " 21 ", TenderID: " 123 ",
		},
	})
	require.NoError(t, err)

	page := fake.queries[0]
	assert.Equal(t, "joint_bidders_triples", page.GetTable())
	assert.True(t, page.GetScope().GetAllRegions())
	assert.Equal(t, uint64(1), page.GetPage().GetOffset())
	assert.Equal(t, []string{"participant_3_total ASC", "id ASC"}, jointBiddersSorted(page.GetOrderBy()))

	where := page.GetWhere()
	assert.Equal(t, anyOf(condition("year", analyticsv1.Operator_OPERATOR_IN, integerValues([]int32{2025, 2024})...)),
		clause(t, where, "year"))
	assert.Equal(t, anyOf(condition("month", analyticsv1.Operator_OPERATOR_IN, integerValues([]int32{0, 12})...)),
		clause(t, where, "month"))
	assert.Equal(t, anyOf(condition("trade_methods", analyticsv1.Operator_OPERATOR_HAS_ANY, textValues("Из одного источника")...)),
		clause(t, where, "trade_methods"))
	assert.Equal(t, anyOf(condition("joint_tender_count", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, integerValues([]int32{4})...)),
		clause(t, where, "joint_tender_count"))
	assert.Equal(t, anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{21})...)),
		clause(t, where, "id"))
	assert.Equal(t, anyOf(
		condition("joint_tender_numbers", analyticsv1.Operator_OPERATOR_STARTS_WITH, textValues("123")...),
		condition("joint_tender_ids", analyticsv1.Operator_OPERATOR_HAS_ANY, integerValues([]int64{123})...),
	), clause(t, where, "joint_tender_numbers"))

	in, contains := analyticsv1.Operator_OPERATOR_IN, analyticsv1.Operator_OPERATOR_CONTAINS
	bins := clausesOn(where, "participant_bin_3")
	require.Len(t, bins, 4, "two requested BINs and two searches")
	assert.Equal(t, anyOf(
		condition("participant_bin_1", in, textValues("100")...),
		condition("participant_bin_2", in, textValues("100")...),
		condition("participant_bin_3", in, textValues("100")...),
	), bins[0])
	assert.Equal(t, anyOf(
		condition("participant_bin_1", in, textValues("300")...),
		condition("participant_bin_2", in, textValues("300")...),
		condition("participant_bin_3", in, textValues("300")...),
	), bins[1])
	assert.Equal(t, anyOf(
		condition("participant_bin_1", contains, textValues(" альфа")...),
		condition("participant_name_1", contains, textValues(" альфа")...),
		condition("participant_bin_2", contains, textValues(" альфа")...),
		condition("participant_name_2", contains, textValues(" альфа")...),
		condition("participant_bin_3", contains, textValues(" альфа")...),
		condition("participant_name_3", contains, textValues(" альфа")...),
	), bins[2])
	assert.Equal(t, textValues("20"), bins[3].GetAnyOf()[0].GetValues())
	assert.Len(t, where, 10)

	require.Len(t, cobidders, 1)
	triple := cobidders[0]
	require.NotNil(t, triple.ParticipantBIN3)
	require.NotNil(t, triple.Participant3Total)
	require.NotNil(t, triple.Participant3Percentage)
	assert.Equal(t, "300", *triple.ParticipantBIN3)
	assert.Equal(t, 30, *triple.Participant3Total)
	assert.InDelta(t, 23.3, *triple.Participant3Percentage, 1e-9)
	assert.Equal(t, int64(21), triple.ID)
}

func TestJointBiddersSearchTextThatIsNotANumber(t *testing.T) {
	t.Parallel()
	group, ok := jointBiddersGroupOf(0)
	require.True(t, ok)

	where := group.clauses(export.GetIndicatorFilter{
		SearchText: export.SortOption{ContractID: "12a", TenderID: "007"},
	})

	assert.Equal(t, anyOf(condition("id", analyticsv1.Operator_OPERATOR_STARTS_WITH, textValues("12a")...)), clause(t, where, "id"))
	// PostgreSQL compares the identifier's text, which has no leading zero.
	assert.Equal(t, anyOf(condition("joint_tender_numbers", analyticsv1.Operator_OPERATOR_STARTS_WITH, textValues("007")...)),
		clause(t, where, "joint_tender_numbers"))
}

func TestJointBiddersOrder(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		size     int32
		criteria []string
		want     []string
	}{
		{"default", 2, nil, []string{"max_percentage DESC", "id ASC"}},
		{"unknown field", 2, []string{"name ASC"}, []string{"max_percentage DESC", "id ASC"}},
		{"identifier", 2, []string{"id DESC"}, []string{"id DESC"}},
		{"share ascending", 2, []string{"max_percentage ASC"}, []string{"max_percentage ASC", "id ASC"}},
		{"first known criterion", 2, []string{"name ASC", "fc.year DESC"}, []string{"year DESC", "id ASC"}},
		{"participant of a pair", 2, []string{"participant_2_percentage DESC"}, []string{"participant_2_percentage DESC", "id ASC"}},
		{"third participant of a pair", 2, []string{"participant_3_total DESC"}, []string{"id ASC"}},
		{"third participant of a triple", 3, []string{"participant_3_percentage DESC"}, []string{"participant_3_percentage DESC", "id ASC"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			group, ok := jointBiddersGroupOf(test.size)
			require.True(t, ok)
			assert.Equal(t, test.want, jointBiddersSorted(group.order(test.criteria)))
		})
	}
}

func TestJointBiddersOtherParticipantCountsMatchNothing(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{}
	reads := newTablesClient(t, fake).JointBiddersReads()

	cobidders, total, err := listWithCount(t.Context(), reads, export.GetIndicatorFilter{Limit: 5, ParticipantCount: 4})
	require.NoError(t, err)
	assert.Empty(t, cobidders)
	assert.NotNil(t, cobidders)
	assert.Zero(t, total)

	batch, err := reads.ListExportBatch(t.Context(), export.GetIndicatorFilter{ParticipantCount: 4}, 0, 10)
	require.NoError(t, err)
	assert.Empty(t, batch)
	assert.Empty(t, fake.queries)
}

func TestJointBiddersListAllExportsInShareOrder(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		"joint_bidders_pairs": {jointBiddersPairRow(31), jointBiddersPairRow(32)},
	}}
	reads := newTablesClient(t, fake).JointBiddersReads()

	filter := export.GetIndicatorFilter{
		IsFetchAll: true, SortCriteria: []string{"year ASC"}, Years: []int32{2025},
		Regions: region.Regions{region.FromInt32(4)},
	}
	cobidders, err := reads.List(t.Context(), filter)
	require.NoError(t, err)

	require.Len(t, fake.exports, 1)
	assert.Empty(t, fake.queries)
	request := fake.exports[0]
	assert.Equal(t, "joint_bidders_pairs", request.GetTable())
	assert.Equal(t, []int32{4}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Len(t, request.GetWhere(), 1)
	// A complete list ignores the sort, as in PostgreSQL.
	assert.Equal(t, []string{"max_percentage DESC", "id ASC"}, jointBiddersSorted(request.GetOrderBy()))
	require.Len(t, cobidders, 2)
	assert.Equal(t, int64(32), cobidders[1].ID)

	total, err := reads.Count(t.Context(), filter)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, "joint_bidders_pairs", fake.queries[0].GetTable())
}

func TestJointBiddersExportBatchFollowsCursor(t *testing.T) {
	t.Parallel()
	cursor := tableRows{{"max_percentage": numberCell(55.5)}}
	fake := &tablesFake{}
	fake.answer = func(request *analyticsv1.QueryRequest) tableRows {
		if len(request.GetColumns()) == 1 && request.GetColumns()[0] == "max_percentage" {
			return cursor
		}
		return tableRows{jointBiddersTripleRow(41)}
	}
	reads := newTablesClient(t, fake).JointBiddersReads()
	filter := export.GetIndicatorFilter{
		ParticipantCount: 3, Months: []int32{5}, Regions: region.Regions{region.FromInt32(4)},
	}

	cobidders, err := reads.ListExportBatch(t.Context(), filter, 40, 1500)
	require.NoError(t, err)
	require.Len(t, cobidders, 1)
	assert.Equal(t, int64(41), cobidders[0].ID)

	require.Len(t, fake.queries, 2, "the cursor, then one page of the batch")
	lookup, batch := fake.queries[0], fake.queries[1]
	assert.Equal(t, "joint_bidders_triples", lookup.GetTable())
	assert.True(t, lookup.GetScope().GetAllRegions(), "PostgreSQL reads the cursor without a region filter")
	assert.Equal(t, []*analyticsv1.Clause{anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{40})...))},
		lookup.GetWhere())
	assert.Equal(t, uint32(1), lookup.GetPage().GetLimit())

	assert.Equal(t, "joint_bidders_triples", batch.GetTable())
	assert.Equal(t, []int32{4}, batch.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, []string{"max_percentage DESC", "id ASC"}, jointBiddersSorted(batch.GetOrderBy()))
	assert.Equal(t, uint32(maxPageSize), batch.GetPage().GetLimit(), "a batch above the page limit is read in pages")
	share := numberValues(55.5)
	assert.Equal(t, []*analyticsv1.Clause{
		anyOf(condition("month", analyticsv1.Operator_OPERATOR_IN, integerValues([]int32{5})...)),
		anyOf(condition("max_percentage", analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, share...)),
		anyOf(
			condition("max_percentage", analyticsv1.Operator_OPERATOR_LESS, share...),
			condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{40})...),
		),
	}, batch.GetWhere())

	// A cursor that is not in the table ends the export.
	cursor = nil
	fake.queries = nil
	cobidders, err = reads.ListExportBatch(t.Context(), filter, 40, 10)
	require.NoError(t, err)
	assert.Empty(t, cobidders)
	assert.Len(t, fake.queries, 1)

	// The first batch has no cursor.
	fake.queries = nil
	_, err = reads.ListExportBatch(t.Context(), export.GetIndicatorFilter{}, 0, 10)
	require.NoError(t, err)
	require.Len(t, fake.queries, 1)
	assert.Equal(t, "joint_bidders_pairs", fake.queries[0].GetTable())
	assert.Empty(t, fake.queries[0].GetWhere())
}

func TestJointBiddersAvailableYearsAndLastUpdated(t *testing.T) {
	t.Parallel()
	published := time.Date(2026, 10, 1, 3, 0, 0, 0, time.UTC)
	fake := &tablesFake{
		tables: map[string]tableRows{
			"joint_bidders_pairs":   {{"year": integerCell(2025)}, {"year": integerCell(2023)}},
			"joint_bidders_triples": {{"year": integerCell(2024)}, {"year": integerCell(2023)}},
		},
		publishedAt: timestamppb.New(published),
	}
	reads := newTablesClient(t, fake).JointBiddersReads()

	years, err := reads.AvailableYears(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2024, 2023}, years)
	require.Len(t, fake.queries, 2)
	for _, query := range fake.queries {
		assert.True(t, query.GetDistinct())
		assert.True(t, query.GetScope().GetAllRegions())
		assert.Equal(t, []string{"year"}, query.GetColumns())
	}
	assert.Equal(t, "joint_bidders_pairs", fake.queries[0].GetTable())
	assert.Equal(t, "joint_bidders_triples", fake.queries[1].GetTable())

	at, err := reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	require.NotNil(t, at)
	assert.True(t, published.Equal(*at))
}
