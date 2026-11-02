package analytics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

var minimalDumpingColumns = []string{
	"id", "dumping_percentage", "total_planned_sum", "total_contract_sum", "fakt_trade_name",
	"customer_bin", "customer_name", "supplier_bin", "supplier_name", "region_id", "year", "contract_date",
	"trd_buy_id", "trd_buy_number_anno",
}

func minimalDumpingRows() []*analyticsv1.Row {
	return []*analyticsv1.Row{
		{Cells: []*analyticsv1.Cell{
			integerCell(9), numberCell(1.25), numberCell(200), numberCell(197.5), textCell("Тендер"),
			textCell("100"), textCell("Акимат"), textCell("200"), textCell("ТОО"), integerCell(4), integerCell(2025),
			// 20:00 UTC on 30 June is already 1 July in Kazakhstan.
			{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC))}},
			integerCell(70), textCell("70-1"),
		}},
		// A row whose optional values are all missing.
		{Cells: []*analyticsv1.Cell{integerCell(10), {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}}},
	}
}

func TestMinimalDumpingListSendsFilterScopeSortAndPage(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: minimalDumpingColumns, rows: minimalDumpingRows()}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	_, err := reads.List(t.Context(), export.GetIndicatorFilter{
		Limit: 50, Offset: 100,
		SortCriteria: []string{"mdc.total_planned_sum DESC"},
		Regions:      region.Regions{region.FromInt32(4), region.FromInt32(7)},
		Years:        []int32{2024, 2025},
		Months:       []int32{7},
		TradeMethods: []string{"Тендер", "Аукцион"},
		SearchText: export.SortOption{
			Customer: "акимат", CustomerBIN: "100", Supplier: "тоо", SupplierBIN: "200",
			ContractID: "9", TenderID: "70",
		},
	})
	require.NoError(t, err)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "minimal_dumping", request.GetTable())
	assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
	assert.False(t, request.GetScope().GetAllRegions())
	assert.Equal(t, uint32(50), request.GetPage().GetLimit())
	assert.Equal(t, uint64(100), request.GetPage().GetOffset())
	assert.Empty(t, request.GetColumns(), "every column is read")
	require.Len(t, request.GetOrderBy(), 1)
	assert.Equal(t, "total_planned_sum", request.GetOrderBy()[0].GetColumn())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())

	where := request.GetWhere()
	require.Len(t, where, 9)
	year := clause(t, where, "year").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, year.GetOp())
	assert.Equal(t, int64(2024), year.GetValues()[0].GetInteger())
	assert.Equal(t, int64(2025), year.GetValues()[1].GetInteger())
	month := clause(t, where, "contract_date").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_MONTH_IN, month.GetOp())
	assert.Equal(t, int64(7), month.GetValues()[0].GetInteger())
	method := clause(t, where, "fakt_trade_name").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, method.GetOp())
	assert.Equal(t, "Аукцион", method.GetValues()[1].GetText())

	customer := clause(t, where, "customer_name").GetAnyOf()
	require.Len(t, customer, 2, "customer search matches the BIN or the name")
	assert.Equal(t, "customer_bin", customer[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customer[1].GetOp())
	assert.Equal(t, "акимат", customer[1].GetValues()[0].GetText())
	supplier := clause(t, where, "supplier_name").GetAnyOf()
	require.Len(t, supplier, 2, "supplier search matches the BIN or the name")
	assert.Equal(t, "тоо", supplier[1].GetValues()[0].GetText())

	// The BIN-only searches are clauses of their own.
	var binOnly []string
	for _, candidate := range where {
		conditions := candidate.GetAnyOf()
		if len(conditions) == 1 && conditions[0].GetOp() == analyticsv1.Operator_OPERATOR_CONTAINS {
			binOnly = append(binOnly, conditions[0].GetColumn()+"="+conditions[0].GetValues()[0].GetText())
		}
	}
	assert.Equal(t, []string{"customer_bin=100", "supplier_bin=200"}, binOnly)

	id := clause(t, where, "id").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, id.GetOp())
	assert.Equal(t, "9", id.GetValues()[0].GetText())

	tender := clause(t, where, "trd_buy_id").GetAnyOf()
	require.Len(t, tender, 2, "a numeric tender search matches the number prefix or the exact identifier")
	assert.Equal(t, "trd_buy_number_anno", tender[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, tender[0].GetOp())
	assert.Equal(t, int64(70), tender[1].GetValues()[0].GetInteger())

	for _, candidate := range where {
		for _, condition := range candidate.GetAnyOf() {
			assert.NotEqual(t, "region_id", condition.GetColumn(), "regions travel in the scope only")
		}
	}
}

func TestMinimalDumpingListWithoutSortOrFilterReliesOnKeyOrder(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	// The single-value year and trade method are used when the lists are empty.
	_, err := reads.List(t.Context(), export.GetIndicatorFilter{
		Limit: 10, Years: []int32{2023}, TradeMethods: []string{"Аукцион"}, SortCriteria: []string{"unknown_field ASC"},
	})
	require.NoError(t, err)

	request := fake.queries[0]
	assert.True(t, request.GetScope().GetAllRegions(), "a user without assigned regions reads every region")
	assert.Empty(t, request.GetOrderBy(), "an unsupported sort field falls back to the table's key order")
	require.Len(t, request.GetWhere(), 2)
	assert.Equal(t, int64(2023), clause(t, request.GetWhere(), "year").GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Equal(t, "Аукцион", clause(t, request.GetWhere(), "fakt_trade_name").GetAnyOf()[0].GetValues()[0].GetText())
}

func TestMinimalDumpingSortFields(t *testing.T) {
	t.Parallel()

	for field, column := range map[string]string{
		"id": "id", "customer_bin": "customer_bin", "supplier_bin": "supplier_bin",
		"dumping_percentage": "dumping_percentage", "total_planned_sum": "total_planned_sum",
		"total_contract_sum": "total_contract_sum", "year": "year", "region_id": "region_id",
	} {
		orderBy := orderOf([]string{field + " ASC"}, minimalDumpingSortable)
		require.Len(t, orderBy, 1, field)
		assert.Equal(t, column, orderBy[0].GetColumn())
		assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_ASC, orderBy[0].GetDirection())
	}
}

func TestMinimalDumpingListMapsEveryField(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: minimalDumpingColumns, rows: minimalDumpingRows()}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	contracts, err := reads.List(t.Context(), export.GetIndicatorFilter{Limit: 10})
	require.NoError(t, err)

	date := "2025-07-01"
	assert.Equal(t, []analysis.MinimalDumpingContract{
		{DumpingContractBase: analysis.DumpingContractBase{
			ID: 9, DumpingPercentage: 1.25, TotalPlannedSum: 200, TotalContractSum: 197.5,
			FaktTradeName: "Тендер", CustomerBIN: "100", SupplierBIN: "200", RegionID: 4, Year: 2025,
			LastContractDate: &date,
			Customer:         company.Company{BIN: "100", NameRu: "Акимат"},
			Supplier:         company.Company{BIN: "200", NameRu: "ТОО"},
		}},
		// Missing values are zero values; a missing date stays absent.
		{DumpingContractBase: analysis.DumpingContractBase{ID: 10}},
	}, contracts)
	assert.True(t, contracts[0].CreatedAt.IsZero(), "the table does not record a creation time")
}

func TestMinimalDumpingFetchAllReadsTheWholeExportStream(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: minimalDumpingColumns, rows: minimalDumpingRows()}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	contracts, err := reads.List(t.Context(), export.GetIndicatorFilter{
		IsFetchAll: true, Years: []int32{2024}, Regions: region.Regions{region.FromInt32(5)},
		// Paging and sorting do not apply to a full read.
		Limit: 10, Offset: 20, SortCriteria: []string{"year DESC"},
	})
	require.NoError(t, err)

	require.Len(t, contracts, 2)
	assert.Equal(t, int64(9), contracts[0].ID)
	assert.Equal(t, "Акимат", contracts[0].Customer.NameRu)
	assert.Equal(t, int64(10), contracts[1].ID)
	assert.Empty(t, fake.queries)
	request := fake.exportRequest
	assert.Equal(t, "minimal_dumping", request.GetTable())
	assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, request.GetWhere(), 1)
	assert.Equal(t, int64(2024), clause(t, request.GetWhere(), "year").GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Empty(t, request.GetOrderBy(), "a full read is in the table's key order")
}

func TestMinimalDumpingExportBatchContinuesAfterTheCursor(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: minimalDumpingColumns, rows: minimalDumpingRows()}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	batch, err := reads.ListExportBatch(t.Context(), export.GetIndicatorFilter{
		Regions: region.Regions{region.FromInt32(5)}, Years: []int32{2025},
		// A batch is in key order whatever the list is sorted by.
		Limit: 10, Offset: 20, SortCriteria: []string{"year DESC"},
	}, 8, 500)
	require.NoError(t, err)

	require.Len(t, batch, 2)
	assert.Equal(t, int64(9), batch[0].ID)
	assert.Equal(t, "ТОО", batch[0].Supplier.NameRu)
	request := fake.queries[0]
	assert.Equal(t, "minimal_dumping", request.GetTable())
	assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, request.GetWhere(), 2)
	assert.Equal(t, int64(2025), clause(t, request.GetWhere(), "year").GetAnyOf()[0].GetValues()[0].GetInteger())
	after := clause(t, request.GetWhere(), "id").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, after.GetOp())
	assert.Equal(t, int64(8), after.GetValues()[0].GetInteger())
	assert.Equal(t, uint32(500), request.GetPage().GetLimit())
	assert.Zero(t, request.GetPage().GetOffset())
	assert.Empty(t, request.GetOrderBy(), "batches rely on the table's key order")
}

func TestMinimalDumpingCountAsksForTheTotalOnly(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	count, err := reads.Count(t.Context(), export.GetIndicatorFilter{
		Regions: region.Regions{region.FromInt32(5)}, Months: []int32{3}, Limit: 50,
	})
	require.NoError(t, err)

	assert.Equal(t, int64(42), count)
	request := fake.queries[0]
	assert.Equal(t, "minimal_dumping", request.GetTable())
	assert.True(t, request.GetWithTotal())
	assert.Zero(t, request.GetPage().GetLimit(), "a count asks for no rows")
	assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, request.GetWhere(), 1)
	assert.Equal(t, int64(3), clause(t, request.GetWhere(), "contract_date").GetAnyOf()[0].GetValues()[0].GetInteger())
}

func TestMinimalDumpingFilterValuesAndLastUpdate(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{
		columns: []string{"year"},
		rows:    []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(2025)}}, {Cells: []*analyticsv1.Cell{integerCell(2024)}}},
	}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	years, err := reads.AvailableYears(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2024}, years)
	yearsQuery := fake.queries[0]
	assert.Equal(t, "minimal_dumping", yearsQuery.GetTable())
	assert.True(t, yearsQuery.GetDistinct())
	assert.Equal(t, []string{"year"}, yearsQuery.GetColumns())
	assert.True(t, yearsQuery.GetScope().GetAllRegions(), "filter values are not rows of a region")
	assert.Equal(t, "year", yearsQuery.GetOrderBy()[0].GetColumn())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, yearsQuery.GetOrderBy()[0].GetDirection())

	fake.columns = []string{"fakt_trade_name"}
	fake.rows = []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{textCell("")}}, {Cells: []*analyticsv1.Cell{textCell("Аукцион")}}}
	methods, err := reads.AvailableTradeMethods(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"Аукцион"}, methods, "an empty name is not a filter value")
	methodsQuery := fake.queries[1]
	assert.Equal(t, "minimal_dumping", methodsQuery.GetTable())
	assert.True(t, methodsQuery.GetDistinct())
	assert.Equal(t, []string{"fakt_trade_name"}, methodsQuery.GetColumns())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_ASC, methodsQuery.GetOrderBy()[0].GetDirection())

	lastUpdatedAt, err := reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	assert.Nil(t, lastUpdatedAt, "nothing published yet")

	publishedAt := time.Date(2026, 10, 13, 18, 30, 0, 0, time.UTC)
	fake.publishedAt = timestamppb.New(publishedAt)
	lastUpdatedAt, err = reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	require.NotNil(t, lastUpdatedAt)
	assert.True(t, publishedAt.Equal(*lastUpdatedAt))
}

func TestMinimalDumpingLargePageIsReadAsConsecutivePages(t *testing.T) {
	t.Parallel()
	// The fake answers every query with a full page of the analytics service's page limit.
	fullPage := make([]*analyticsv1.Row, maxPageSize)
	for i := range fullPage {
		fullPage[i] = &analyticsv1.Row{Cells: []*analyticsv1.Cell{integerCell(int64(i + 1))}}
	}
	fake := &fakeAnalytics{columns: []string{"id"}, rows: fullPage}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	batch, err := reads.ListExportBatch(t.Context(), export.GetIndicatorFilter{Years: []int32{2025}}, 8, 2500)
	require.NoError(t, err)

	assert.Len(t, batch, 2500, "a batch is exactly as long as asked, so the caller knows more rows follow")
	require.Len(t, fake.queries, 3)
	for i, want := range []struct {
		limit  uint32
		offset uint64
	}{{1000, 0}, {1000, 1000}, {500, 2000}} {
		request := fake.queries[i]
		assert.Equal(t, want.limit, request.GetPage().GetLimit())
		assert.Equal(t, want.offset, request.GetPage().GetOffset())
		// Every page continues the same read: same cursor, same filter.
		require.Len(t, request.GetWhere(), 2)
		assert.Equal(t, int64(8), clause(t, request.GetWhere(), "id").GetAnyOf()[0].GetValues()[0].GetInteger())
	}
}

func TestMinimalDumpingLargePageStopsAtTheLastRow(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: []string{"id"}, rows: []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(1)}}}}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	contracts, err := reads.List(t.Context(), export.GetIndicatorFilter{Limit: 4000, Offset: 30})
	require.NoError(t, err)

	assert.Len(t, contracts, 1)
	require.Len(t, fake.queries, 1, "a short page is the last one")
	assert.Equal(t, uint32(1000), fake.queries[0].GetPage().GetLimit())
	assert.Equal(t, uint64(30), fake.queries[0].GetPage().GetOffset())
}

func TestMinimalDumpingPageOfNoRowsIsNotAskedFor(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: []string{"id"}, rows: []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(1)}}}}
	reads := newTestClient(t, fake).MinimalDumpingReads()

	contracts, err := reads.List(t.Context(), export.GetIndicatorFilter{Limit: 0})
	require.NoError(t, err)

	assert.Empty(t, contracts)
	assert.Empty(t, fake.queries, "the analytics service refuses a query for neither rows nor a total")
}
