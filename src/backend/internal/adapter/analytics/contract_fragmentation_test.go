package analytics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

func contractFragmentationIntegersCell(values ...int64) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Integers{Integers: &analyticsv1.IntegerList{Values: values}}}
}

func contractFragmentationRow(id int64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"id":                    integerCell(id),
		"customer_bin":          textCell("100"),
		"customer_name":         textCell("Акимат"),
		"customer_full_name":    textCell("ГУ Акимат"),
		"supplier_bin":          textCell("200"),
		"supplier_name":         textCell("Ромашка"),
		"supplier_full_name":    textCell("ТОО Ромашка"),
		"ref_enstru_code":       textCell("172311.500.000001"),
		"ref_enstru_name":       textCell("Бумага — офисная"),
		"ref_enstru_desc":       textCell("Бумага"),
		"ref_enstru_extra_desc": textCell("офисная"),
		"fakt_trade_name":       textCell("Из одного источника путем прямого заключения договора"),
		"region_id":             integerCell(4),
		"year":                  integerCell(2025),
		"month_start":           integerCell(4),
		"month_end":             integerCell(6),
		"block_months":          contractFragmentationIntegersCell(4, 5, 6),
		"total_sum":             numberCell(900.5),
		"avg_month_sum":         numberCell(450.25),
		"months_count":          integerCell(2),
		"contract_count":        integerCell(3),
		"month_sum_04":          numberCell(400),
		// A month whose payments sum to nothing still has a sum.
		"month_sum_06":         numberCell(0),
		"contract_ids":         contractFragmentationIntegersCell(11, 12, 13),
		"trd_buy_ids":          contractFragmentationIntegersCell(70),
		"trd_buy_numbers_anno": {Kind: &analyticsv1.Cell_Texts{Texts: &analyticsv1.TextList{Values: []string{"70-1"}}}},
	}
}

func TestContractFragmentationListMapsFilterScopeAndSort(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		"contract_fragmentation": {contractFragmentationRow(9), {"id": integerCell(10)}},
	}}
	reads := newTablesClient(t, fake).ContractFragmentationReads()

	groups, err := reads.List(t.Context(), export.GetIndicatorFilter{
		ExactID:      new(int64(9)),
		Limit:        50,
		SortCriteria: []string{"cf.contract_count ASC"},
		Regions:      region.Regions{region.FromInt32(4), region.FromInt32(7)},
		Years:        []int32{2025},
		Months:       []int32{5, 9},
		TradeMethods: []string{"Из одного источника путем прямого заключения договора"},
		TruCode:      "1723",
		SearchText:   export.SortOption{Customer: "акимат", SupplierBIN: "200", Supplier: "ignored", ContractID: "12", TenderID: "70"},
	})
	require.NoError(t, err)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "contract_fragmentation", request.GetTable())
	assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, uint32(50), request.GetPage().GetLimit())
	assert.Zero(t, request.GetPage().GetOffset())
	assert.False(t, request.GetWithTotal())
	assert.Empty(t, request.GetColumns())
	require.Len(t, request.GetOrderBy(), 1)
	assert.Equal(t, "contract_count", request.GetOrderBy()[0].GetColumn())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_ASC, request.GetOrderBy()[0].GetDirection())

	where := request.GetWhere()
	require.Len(t, where, 9)
	assert.Empty(t, clausesOn(where, "region_id"), "regions travel in the scope only")

	exact := where[0].GetAnyOf()
	require.Len(t, exact, 1)
	assert.Equal(t, "id", exact[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, exact[0].GetOp())
	assert.Equal(t, int64(9), exact[0].GetValues()[0].GetInteger())

	year := clause(t, where, "year").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, year.GetOp())
	assert.Equal(t, int64(2025), year.GetValues()[0].GetInteger())

	months := clause(t, where, "block_months").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_HAS_ANY, months.GetOp(), "a month inside the block matches the group")
	assert.Equal(t, []int64{5, 9}, []int64{months.GetValues()[0].GetInteger(), months.GetValues()[1].GetInteger()})

	method := clause(t, where, "fakt_trade_name").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, method.GetOp())
	assert.Equal(t, "Из одного источника путем прямого заключения договора", method.GetValues()[0].GetText())

	code := clause(t, where, "ref_enstru_code").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, code.GetOp())
	assert.Equal(t, "1723", code.GetValues()[0].GetText())

	customer := clause(t, where, "customer_name").GetAnyOf()
	require.Len(t, customer, 3, "a customer is matched by BIN, name, or full name")
	assert.Equal(t, "customer_bin", customer[0].GetColumn())
	assert.Equal(t, "customer_full_name", customer[2].GetColumn())
	for _, condition := range customer {
		assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, condition.GetOp())
		assert.Equal(t, "акимат", condition.GetValues()[0].GetText())
	}
	supplier := clause(t, where, "supplier_name").GetAnyOf()
	require.Len(t, supplier, 3)
	assert.Equal(t, "supplier_bin", supplier[0].GetColumn())
	assert.Equal(t, "supplier_full_name", supplier[2].GetColumn())
	assert.Equal(t, "200", supplier[1].GetValues()[0].GetText(), "the BIN search wins over the name search")

	identifier := clause(t, where, "contract_ids").GetAnyOf()
	require.Len(t, identifier, 2, "the group's identifier or one of its contracts'")
	assert.Equal(t, "id", identifier[0].GetColumn())
	for _, condition := range identifier {
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, condition.GetOp())
		assert.Equal(t, "12", condition.GetValues()[0].GetText())
	}

	tender := clause(t, where, "trd_buy_ids").GetAnyOf()
	require.Len(t, tender, 2, "a numeric tender search matches the number prefix or the exact identifier")
	assert.Equal(t, "trd_buy_numbers_anno", tender[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, tender[0].GetOp())
	assert.Equal(t, "70", tender[0].GetValues()[0].GetText())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_HAS_ANY, tender[1].GetOp())
	assert.Equal(t, int64(70), tender[1].GetValues()[0].GetInteger())

	require.Len(t, groups, 2)
	assert.Equal(t, analysis.ContractFragmentation{
		ID:                 9,
		CustomerBIN:        "100",
		SupplierBIN:        "200",
		RefEnstruCode:      "172311.500.000001",
		RefEnstruName:      new("Бумага — офисная"),
		RefEnstruDesc:      new("Бумага"),
		RefEnstruExtraDesc: new("офисная"),
		FaktTradeName:      "Из одного источника путем прямого заключения договора",
		RegionID:           4,
		Year:               2025,
		MonthStart:         4,
		MonthEnd:           6,
		TotalSum:           900.5,
		AvgMonthSum:        450.25,
		MonthsCount:        2,
		ContractCount:      3,
		MonthSums:          map[int32]float64{4: 400, 6: 0},
	}, groups[0], "companies and contracts are attached by the service")
	assert.Equal(t, analysis.ContractFragmentation{ID: 10, MonthSums: map[int32]float64{}}, groups[1],
		"a TRU code without a description has no name, and a month without payments no sum")
}

func TestContractFragmentationListDefaults(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		"contract_fragmentation": {
			{"id": integerCell(1), "ref_enstru_name": textCell(""), "month_sum_12": numberCell(7)},
		},
	}}
	reads := newTablesClient(t, fake).ContractFragmentationReads()

	groups, err := reads.List(t.Context(), export.GetIndicatorFilter{
		Limit: 20, Years: []int32{2024, 2023}, TradeMethods: []string{"a", "b"},
		SearchText: export.SortOption{ID: "5", TenderID: "123-ОК"},
	})
	require.NoError(t, err)

	require.Len(t, groups, 1)
	assert.Nil(t, groups[0].RefEnstruName, "an empty name is no name")
	assert.Equal(t, map[int32]float64{12: 7}, groups[0].MonthSums)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.True(t, request.GetScope().GetAllRegions())
	require.Len(t, request.GetOrderBy(), 1)
	assert.Equal(t, "total_sum", request.GetOrderBy()[0].GetColumn(), "the largest groups first")
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())

	where := request.GetWhere()
	require.Len(t, where, 4)
	assert.Len(t, clause(t, where, "year").GetAnyOf()[0].GetValues(), 2)
	assert.Len(t, clause(t, where, "fakt_trade_name").GetAnyOf()[0].GetValues(), 2)
	assert.Equal(t, "5", clause(t, where, "contract_ids").GetAnyOf()[1].GetValues()[0].GetText(),
		"the identifier search is used when no contract identifier is given")
	tender := clause(t, where, "trd_buy_numbers_anno").GetAnyOf()
	require.Len(t, tender, 1, "a tender search that is not a number matches the announcement number only")
	assert.Equal(t, "123-ОК", tender[0].GetValues()[0].GetText())

	// A page of no rows is not asked for: The analytics service rejects it.
	groups, err = reads.List(t.Context(), export.GetIndicatorFilter{})
	require.NoError(t, err)
	assert.Empty(t, groups)
	assert.Len(t, fake.queries, 1)

	groups, err = reads.List(t.Context(), export.GetIndicatorFilter{Limit: 30, Offset: 60})
	require.NoError(t, err)
	assert.Empty(t, groups, "a page past the last group")
	require.Len(t, fake.queries, 2)
	assert.Equal(t, uint32(30), fake.queries[1].GetPage().GetLimit())
	assert.Equal(t, uint64(60), fake.queries[1].GetPage().GetOffset())
	assert.Empty(t, fake.queries[1].GetWhere())
}

func TestContractFragmentationFetchAllReadsTheWholeExportStream(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		"contract_fragmentation": {contractFragmentationRow(1), contractFragmentationRow(2), contractFragmentationRow(3)},
	}}
	reads := newTablesClient(t, fake).ContractFragmentationReads()

	groups, err := reads.List(t.Context(), export.GetIndicatorFilter{
		IsFetchAll: true, Years: []int32{2024}, Regions: region.Regions{region.FromInt32(5)},
		SortCriteria: []string{"total_sum DESC"},
	})
	require.NoError(t, err)

	require.Len(t, groups, 3)
	assert.Equal(t, int64(3), groups[2].ID)
	assert.Equal(t, map[int32]float64{4: 400, 6: 0}, groups[2].MonthSums)
	assert.Empty(t, fake.queries)
	require.Len(t, fake.exports, 1)
	request := fake.exports[0]
	assert.Equal(t, "contract_fragmentation", request.GetTable())
	assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, int64(2024), clause(t, request.GetWhere(), "year").GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Empty(t, request.GetOrderBy(), "every group is listed in identifier order, as in PostgreSQL")
}

func TestContractFragmentationExportBatchAndCount(t *testing.T) {
	t.Parallel()
	rows := make(tableRows, 0, 1500)
	for id := range int64(1500) {
		rows = append(rows, contractFragmentationRow(id+11))
	}
	fake := &tablesFake{tables: map[string]tableRows{"contract_fragmentation": rows}}
	reads := newTablesClient(t, fake).ContractFragmentationReads()
	filter := export.GetIndicatorFilter{Regions: region.Regions{region.FromInt32(5)}, Years: []int32{2025}}

	batch, err := reads.ListExportBatch(t.Context(), filter, 10, 4000)
	require.NoError(t, err)

	require.Len(t, fake.queries, 2, "a batch larger than an analytics service page is read in pages")
	for position, request := range fake.queries {
		assert.Equal(t, "contract_fragmentation", request.GetTable())
		assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
		assert.Empty(t, request.GetOrderBy(), "batches rely on the table's key order")
		assert.Equal(t, uint32(1000), request.GetPage().GetLimit())
		assert.Equal(t, uint64(1000*position), request.GetPage().GetOffset())
		where := request.GetWhere()
		require.Len(t, where, 2)
		assert.Equal(t, int64(2025), clause(t, where, "year").GetAnyOf()[0].GetValues()[0].GetInteger())
		after := clause(t, where, "id").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, after.GetOp())
		assert.Equal(t, int64(10), after.GetValues()[0].GetInteger())
	}
	require.Len(t, batch, 1500)
	assert.Equal(t, int64(11), batch[0].ID)
	assert.Equal(t, int64(1510), batch[1499].ID)
	assert.Equal(t, "172311.500.000001", batch[0].RefEnstruCode)
	assert.InDelta(t, 900.5, batch[0].TotalSum, 0)

	fake.queries = nil
	batch, err = reads.ListExportBatch(t.Context(), filter, 10, 500)
	require.NoError(t, err)
	assert.Len(t, batch, 500)
	require.Len(t, fake.queries, 1)
	assert.Equal(t, uint32(500), fake.queries[0].GetPage().GetLimit())

	fake.queries = nil
	count, err := reads.Count(t.Context(), export.GetIndicatorFilter{
		Regions: region.Regions{region.FromInt32(5)}, TruCode: "17", Limit: 50, Offset: 100,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1500), count)
	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "contract_fragmentation", request.GetTable())
	assert.True(t, request.GetWithTotal())
	assert.Zero(t, request.GetPage().GetLimit(), "a count asks for no rows")
	assert.Zero(t, request.GetPage().GetOffset())
	assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, request.GetWhere(), 1)
	assert.Equal(t, "17", clause(t, request.GetWhere(), "ref_enstru_code").GetAnyOf()[0].GetValues()[0].GetText())
}

func TestContractFragmentationContractsCarryTheirPayments(t *testing.T) {
	t.Parallel()
	contractRow := func(groupID, contractID int64) map[string]*analyticsv1.Cell {
		return map[string]*analyticsv1.Cell{"group_id": integerCell(groupID), "contract_id": integerCell(contractID)}
	}
	paymentRow := func(groupID, contractID int64, day string, sum float64) map[string]*analyticsv1.Cell {
		return map[string]*analyticsv1.Cell{
			"group_id": integerCell(groupID), "contract_id": integerCell(contractID), "region_id": integerCell(4),
			"pay_date": textCell(day), "pay_sum": numberCell(sum),
		}
	}
	fake := &tablesFake{tables: map[string]tableRows{
		"contract_fragmentation_contracts": {
			{
				"group_id": integerCell(9), "contract_id": integerCell(11), "region_id": integerCell(4),
				"contract_number_sys": textCell("000011/00"), "contract_date": textCell("2025-04-01"),
				"contract_sum": numberCell(500), "fakt_sum": numberCell(480), "pay_sum": numberCell(450.5),
				"pay_date": textCell("2025-05-20"), "trd_buy_id": integerCell(70), "trd_buy_number_anno": textCell("70-1"),
			},
			contractRow(9, 12),
			contractRow(10, 11),
		},
		"contract_fragmentation_payments": {
			paymentRow(9, 11, "2025-04-15", 200.25),
			paymentRow(9, 11, "2025-05-20", 250.25),
			// The same contract in another group has its own payments.
			paymentRow(10, 11, "2025-07-01", 30),
		},
	}}
	reads := newTablesClient(t, fake).ContractFragmentationReads()

	contracts, err := reads.Contracts(t.Context(), []int64{9, 10, 404}, 1, 2)
	require.NoError(t, err)

	assert.Empty(t, fake.queries, "contracts of a page of groups can exceed one page of a query")
	require.Len(t, fake.exports, 2)
	assert.Equal(t, "contract_fragmentation_payments", fake.exports[0].GetTable())
	assert.Equal(t, "contract_fragmentation_contracts", fake.exports[1].GetTable())
	for _, request := range fake.exports {
		assert.True(t, request.GetScope().GetAllRegions(), "the groups were already read within the user's scope")
		assert.Empty(t, request.GetOrderBy(), "key order: contracts by identifier, payments by day")
		assert.Empty(t, request.GetColumns())
		require.Len(t, request.GetWhere(), 1, "the sum bounds are not conditions")
		groups := request.GetWhere()[0].GetAnyOf()
		require.Len(t, groups, 1)
		assert.Equal(t, "group_id", groups[0].GetColumn())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, groups[0].GetOp())
		require.Len(t, groups[0].GetValues(), 3)
		assert.Equal(t, int64(404), groups[0].GetValues()[2].GetInteger())
	}

	assert.Equal(t, map[int64][]analysis.ContractFragmentationContract{
		9: {
			{
				ID: 11, ContractNumberSys: "000011/00", ContractDate: "2025-04-01",
				ContractSum: 500, FaktSum: 480, PaySum: 450.5, PayDate: "2025-05-20",
				Payments: []analysis.ContractFragmentationPayment{
					{PayDate: "2025-04-15", PaySum: 200.25},
					{PayDate: "2025-05-20", PaySum: 250.25},
				},
			},
			{ID: 12},
		},
		10: {{ID: 11, Payments: []analysis.ContractFragmentationPayment{{PayDate: "2025-07-01", PaySum: 30}}}},
	}, contracts, "a group without contracts has no entry")

	fake.exports = nil
	contracts, err = reads.Contracts(t.Context(), nil, 1, 2)
	require.NoError(t, err)
	assert.Empty(t, contracts)
	assert.NotNil(t, contracts)
	assert.Empty(t, fake.exports, "no groups, nothing to read")
}

func TestContractFragmentationFilterValuesAndLastUpdate(t *testing.T) {
	t.Parallel()
	publishedAt := time.Date(2026, 10, 13, 18, 30, 0, 0, time.UTC)
	fake := &tablesFake{tables: map[string]tableRows{
		"contract_fragmentation": {{"year": integerCell(2025)}, {"year": integerCell(2024)}},
	}}
	reads := newTablesClient(t, fake).ContractFragmentationReads()

	years, err := reads.AvailableYears(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2024}, years)
	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "contract_fragmentation", request.GetTable())
	assert.True(t, request.GetDistinct())
	assert.Equal(t, []string{"year"}, request.GetColumns())
	assert.True(t, request.GetScope().GetAllRegions(), "which years exist does not depend on the user")
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())

	methods, err := reads.AvailableTradeMethods(t.Context())
	require.NoError(t, err)
	assert.Equal(t, indicatormodel.DirectAwardTradeMethods(), methods)
	assert.Len(t, fake.queries, 1, "the methods are the indicator's definition, not a read")

	lastUpdatedAt, err := reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	assert.Nil(t, lastUpdatedAt, "nothing published yet")

	fake.publishedAt = timestamppb.New(publishedAt)
	lastUpdatedAt, err = reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	require.NotNil(t, lastUpdatedAt)
	assert.True(t, publishedAt.Equal(*lastUpdatedAt))
}
