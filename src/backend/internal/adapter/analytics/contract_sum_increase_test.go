package analytics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

var contractSumIncreaseColumns = []string{
	"last_id", "first_id", "contract_sum_diff_percent", "fakt_sum_diff_percent", "first_contract_sum",
	"last_contract_sum", "contract_count", "fakt_trade_name", "customer_bin", "customer_name", "supplier_bin",
	"supplier_name", "region_id", "year", "last_contract_date", "trd_buy_id", "trd_buy_number_anno",
}

func contractSumIncreaseTimeCell(at time.Time) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(at)}}
}

func contractSumIncreaseRows() []*analyticsv1.Row {
	return []*analyticsv1.Row{
		{Cells: []*analyticsv1.Cell{
			integerCell(15), integerCell(9), numberCell(25.5), numberCell(10), numberCell(1000), numberCell(1255),
			integerCell(3), textCell("Тендер"), textCell("100"), textCell("Акимат"), textCell("200"), textCell("ТОО"),
			integerCell(4), integerCell(2025),
			// 20:00 UTC on 30 June is already 1 July in Kazakhstan.
			contractSumIncreaseTimeCell(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC)),
			integerCell(70), textCell("70-1"),
		}},
		// A row whose optional values are all missing.
		{Cells: []*analyticsv1.Cell{integerCell(16), {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}}},
	}
}

func TestContractSumIncreaseListSendsFilterScopeSortAndPage(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	_, err := reads.List(t.Context(), export.GetIndicatorFilter{
		Limit: 50, Offset: 100,
		SortCriteria: []string{"cd.id DESC"},
		Regions:      region.Regions{region.FromInt32(4), region.FromInt32(7)},
		Years:        []int32{2024, 2025},
		Months:       []int32{7, 8},
		TradeMethods: []string{"Тендер", "Аукцион"},
		SearchText: export.SortOption{
			Customer: "акимат", CustomerBIN: "100", Supplier: "тоо", SupplierBIN: "200",
			ID: "15", TenderID: "70",
		},
	})
	require.NoError(t, err)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "contract_sum_increase", request.GetTable())
	assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
	assert.False(t, request.GetScope().GetAllRegions())
	assert.Equal(t, uint32(50), request.GetPage().GetLimit())
	assert.Equal(t, uint64(100), request.GetPage().GetOffset())
	assert.Empty(t, request.GetColumns(), "every column is read")
	require.Len(t, request.GetOrderBy(), 1)
	assert.Equal(t, "last_id", request.GetOrderBy()[0].GetColumn(), "the row identifier is the final contract")
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())

	where := request.GetWhere()
	require.Len(t, where, 9)
	year := clause(t, where, "year").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, year.GetOp())
	assert.Equal(t, int64(2024), year.GetValues()[0].GetInteger())
	assert.Equal(t, int64(2025), year.GetValues()[1].GetInteger())

	month := clause(t, where, "last_contract_date").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_MONTH_IN, month.GetOp())
	assert.Equal(t, int64(7), month.GetValues()[0].GetInteger())
	assert.Equal(t, int64(8), month.GetValues()[1].GetInteger())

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

	id := clause(t, where, "last_id").GetAnyOf()
	require.Len(t, id, 1, "an identifier search matches the identifier shown")
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, id[0].GetOp())
	assert.Equal(t, "15", id[0].GetValues()[0].GetText())

	tender := clause(t, where, "trd_buy_id").GetAnyOf()
	require.Len(t, tender, 2, "a numeric tender search matches the number prefix or the exact identifier")
	assert.Equal(t, "trd_buy_number_anno", tender[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, tender[0].GetOp())
	assert.Equal(t, int64(70), tender[1].GetValues()[0].GetInteger())

	for _, candidate := range where {
		for _, condition := range candidate.GetAnyOf() {
			assert.NotEqual(t, "region_id", condition.GetColumn(), "regions travel in the scope only")
			assert.NotContains(t, []string{"id", "contract_date"}, condition.GetColumn(), "the table has no such column")
		}
	}
}

func TestContractSumIncreaseContractSearchMatchesEitherEndOfTheChain(t *testing.T) {
	t.Parallel()

	// The contract search wins over the identifier search, as in PostgreSQL.
	clauses := contractSumIncreaseClauses(export.GetIndicatorFilter{
		SearchText: export.SortOption{ContractID: "9", ID: "15"},
	})
	require.Len(t, clauses, 1)
	alternatives := clauses[0].GetAnyOf()
	require.Len(t, alternatives, 2)
	assert.Equal(t, "last_id", alternatives[0].GetColumn())
	assert.Equal(t, "first_id", alternatives[1].GetColumn())
	for _, alternative := range alternatives {
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, alternative.GetOp())
		assert.Equal(t, "9", alternative.GetValues()[0].GetText())
	}
}

func TestContractSumIncreaseListWithoutSortOrFilterReliesOnKeyOrder(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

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

func TestContractSumIncreaseSortFields(t *testing.T) {
	t.Parallel()

	for field, column := range map[string]string{
		"id": "last_id", "first_id": "first_id", "last_id": "last_id", "customer_bin": "customer_bin",
		"supplier_bin": "supplier_bin", "contract_sum_diff_percent": "contract_sum_diff_percent",
		"year": "year", "region_id": "region_id",
	} {
		orderBy := orderOf([]string{field + " ASC"}, contractSumIncreaseSortable)
		require.Len(t, orderBy, 1, field)
		assert.Equal(t, column, orderBy[0].GetColumn())
		assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_ASC, orderBy[0].GetDirection())
	}
}

func TestContractSumIncreaseListMapsEveryField(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: contractSumIncreaseColumns, rows: contractSumIncreaseRows()}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	diffs, err := reads.List(t.Context(), export.GetIndicatorFilter{Limit: 10})
	require.NoError(t, err)

	percent, firstSum, lastSum, date := 25.5, 1000.0, 1255.0, "2025-07-01"
	assert.Equal(t, []analysis.ContractDiff{
		{
			// The identifier is the final contract of the chain.
			ID: 15, LastID: 15, FirstID: 9,
			ContractSumDiffPercent: &percent, FirstContractSum: &firstSum, LastContractSum: &lastSum,
			FaktTradeName: "Тендер", CustomerBIN: "100", SupplierBIN: "200", ContractCount: 3,
			RegionID: 4, Year: 2025, LastContractDate: &date,
		},
		// Missing values are zero values; missing numbers and dates stay absent.
		{ID: 16, LastID: 16},
	}, diffs)
	assert.Empty(t, diffs[0].CalculatedAt, "the table does not record a calculation time")
	assert.Empty(t, diffs[0].Customer.NameRu, "company details are added by the service")
}

func TestContractSumIncreaseFetchAllReadsTheWholeExportStream(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: contractSumIncreaseColumns, rows: contractSumIncreaseRows()}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	diffs, err := reads.List(t.Context(), export.GetIndicatorFilter{
		IsFetchAll: true, Months: []int32{12}, Regions: region.Regions{region.FromInt32(5)},
		// Paging and sorting do not apply to a full read.
		Limit: 10, Offset: 20, SortCriteria: []string{"year DESC"},
	})
	require.NoError(t, err)

	require.Len(t, diffs, 2)
	assert.Equal(t, int64(15), diffs[0].ID)
	assert.Equal(t, int64(9), diffs[0].FirstID)
	assert.Equal(t, int64(16), diffs[1].ID)
	assert.Empty(t, fake.queries)
	request := fake.exportRequest
	assert.Equal(t, "contract_sum_increase", request.GetTable())
	assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, request.GetWhere(), 1)
	month := clause(t, request.GetWhere(), "last_contract_date").GetAnyOf()[0]
	assert.Equal(t, int64(12), month.GetValues()[0].GetInteger())
	assert.Empty(t, request.GetOrderBy(), "a full read is in the table's key order")
}

func TestContractSumIncreaseExportBatchContinuesAfterTheCursor(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: contractSumIncreaseColumns, rows: contractSumIncreaseRows()}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	batch, err := reads.ListExportBatch(t.Context(), export.GetIndicatorFilter{
		Regions: region.Regions{region.FromInt32(5)}, Years: []int32{2025},
		// A batch is in key order whatever the list is sorted by.
		Limit: 10, Offset: 20, SortCriteria: []string{"year DESC"},
	}, 14, 500)
	require.NoError(t, err)

	require.Len(t, batch, 2)
	assert.Equal(t, int64(16), batch[1].ID, "the next cursor is the identifier of the last row")
	request := fake.queries[0]
	assert.Equal(t, "contract_sum_increase", request.GetTable())
	assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, request.GetWhere(), 2)
	assert.Equal(t, int64(2025), clause(t, request.GetWhere(), "year").GetAnyOf()[0].GetValues()[0].GetInteger())
	after := clause(t, request.GetWhere(), "last_id").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, after.GetOp())
	assert.Equal(t, int64(14), after.GetValues()[0].GetInteger())
	assert.Equal(t, uint32(500), request.GetPage().GetLimit())
	assert.Zero(t, request.GetPage().GetOffset())
	assert.Empty(t, request.GetOrderBy(), "batches rely on the table's key order, which is last_id")
}

func TestContractSumIncreaseCountAsksForTheTotalOnly(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	count, err := reads.Count(t.Context(), export.GetIndicatorFilter{
		Regions: region.Regions{region.FromInt32(5)}, Months: []int32{3}, Limit: 50,
	})
	require.NoError(t, err)

	assert.Equal(t, int64(42), count)
	request := fake.queries[0]
	assert.Equal(t, "contract_sum_increase", request.GetTable())
	assert.True(t, request.GetWithTotal())
	assert.Zero(t, request.GetPage().GetLimit(), "a count asks for no rows")
	assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, request.GetWhere(), 1)
	month := clause(t, request.GetWhere(), "last_contract_date").GetAnyOf()[0]
	assert.Equal(t, int64(3), month.GetValues()[0].GetInteger())
}

func TestContractSumIncreaseGetByRootIDReadsOneChainOfTheOriginalContract(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{
		// Only the columns the chain view asks for come back.
		columns: contractSumIncreaseByRootColumns,
		rows: []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{
			integerCell(15), integerCell(9), numberCell(25.5), textCell("Тендер"),
			textCell("100"), textCell("200"), integerCell(3), integerCell(4), integerCell(2025),
		}}},
	}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	diff, err := reads.GetByRootID(withRegions(region.Astana), 9)
	require.NoError(t, err)

	percent := 25.5
	assert.Equal(t, &analysis.ContractDiff{
		ID: 15, LastID: 15, FirstID: 9, ContractSumDiffPercent: &percent, FaktTradeName: "Тендер",
		CustomerBIN: "100", SupplierBIN: "200", ContractCount: 3, RegionID: 4, Year: 2025,
	}, diff)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, []int32{int32(region.Astana)}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, "contract_sum_increase", request.GetTable())
	assert.Equal(t, []string{
		"last_id", "first_id", "contract_sum_diff_percent", "fakt_trade_name",
		"customer_bin", "supplier_bin", "contract_count", "region_id", "year",
	}, request.GetColumns())
	assert.Equal(t, uint32(1), request.GetPage().GetLimit())
	assert.Empty(t, request.GetOrderBy(), "the lowest last_id is taken, in key order")
	require.Len(t, request.GetWhere(), 1)
	first := request.GetWhere()[0].GetAnyOf()
	require.Len(t, first, 1)
	assert.Equal(t, "first_id", first[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, first[0].GetOp())
	require.Len(t, first[0].GetValues(), 1)
	assert.Equal(t, int64(9), first[0].GetValues()[0].GetInteger())
}

func TestContractSumIncreaseGetByRootIDReturnsNilWithoutAChain(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{columns: contractSumIncreaseByRootColumns}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	diff, err := reads.GetByRootID(withRegions(region.Astana), 9)
	require.NoError(t, err)
	assert.Nil(t, diff)
}

func TestContractSumIncreaseContractsByRootIDReadsTheWholeChain(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{
		columns: []string{
			"root_id", "contract_id", "contract_sum", "fakt_sum", "parent_id", "customer_bin", "supplier_bin",
			"crdate", "last_update_date", "fin_year", "region_id",
		},
		rows: []*analyticsv1.Row{
			{Cells: []*analyticsv1.Cell{
				integerCell(9), integerCell(12), numberCell(1255), numberCell(900.5), integerCell(9),
				textCell("100"), textCell("200"),
				// Each instant falls on the next calendar day in Kazakhstan.
				contractSumIncreaseTimeCell(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC)),
				contractSumIncreaseTimeCell(time.Date(2025, 7, 9, 19, 30, 0, 0, time.UTC)),
				integerCell(2025), integerCell(4),
			}},
			// A contract whose optional values are all missing.
			{Cells: []*analyticsv1.Cell{integerCell(9), integerCell(15), {}, {}, {}, {}, {}, {}, {}, {}, {}}},
		},
	}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	contracts, err := reads.ContractsByRootID(withRegions(region.Astana), 9)
	require.NoError(t, err)

	assert.Equal(t, []contract.Contract{
		{
			ID: 12, RootID: 9, ParentID: 9, ContractSum: 1255, FaktSum: 900.5,
			CustomerBIN: "100", SupplierBIN: "200", FinYear: 2025,
			CrDate: "2025-07-01", LastUpdateDate: "2025-07-10",
		},
		{ID: 15, RootID: 9},
	}, contracts)

	assert.Empty(t, fake.queries, "a chain is read whole, not as a page")
	request := fake.exportRequest
	assert.Equal(t, "contract_sum_increase_contracts", request.GetTable())
	assert.Equal(t, []int32{int32(region.Astana)}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Empty(t, request.GetColumns())
	assert.Empty(t, request.GetOrderBy(), "contracts come in key order: by contract identifier within the chain")
	require.Len(t, request.GetWhere(), 1)
	root := request.GetWhere()[0].GetAnyOf()
	require.Len(t, root, 1)
	assert.Equal(t, "root_id", root[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, root[0].GetOp())
	require.Len(t, root[0].GetValues(), 1)
	assert.Equal(t, int64(9), root[0].GetValues()[0].GetInteger())
}

func TestContractSumIncreaseContractsByRootIDOfAnUnknownContractIsEmpty(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	contracts, err := reads.ContractsByRootID(withRegions(region.Astana), 9)
	require.NoError(t, err)
	assert.Empty(t, contracts)
}

func TestContractSumIncreaseFilterValuesAndLastUpdate(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{
		columns: []string{"year"},
		rows:    []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(2025)}}, {Cells: []*analyticsv1.Cell{integerCell(2024)}}},
	}
	reads := newTestClient(t, fake).ContractSumIncreaseReads()

	years, err := reads.AvailableYears(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2024}, years)
	yearsQuery := fake.queries[0]
	assert.Equal(t, "contract_sum_increase", yearsQuery.GetTable())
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
	assert.Equal(t, "contract_sum_increase", methodsQuery.GetTable())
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

func TestContractSumIncreaseRootReadsNeedAuthenticatedRegions(t *testing.T) {
	t.Parallel()

	reads := (&Client{}).ContractSumIncreaseReads()
	_, err := reads.GetByRootID(t.Context(), 9)
	require.Error(t, err)
	_, err = reads.ContractsByRootID(t.Context(), 9)
	require.Error(t, err)
}
