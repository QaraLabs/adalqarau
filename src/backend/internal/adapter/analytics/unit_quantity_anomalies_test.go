package analytics

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// unitItemRow is a compared item, with the columns both tables of the
// indicator have.
func unitItemRow(contractID, contractPlanID int64, unitPrice float64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"contract_id":      integerCell(contractID),
		"contract_plan_id": integerCell(contractPlanID),
		"customer_bin":     textCell(fmt.Sprintf("1%011d", contractID)),
		"customer_name":    textCell("Акимат"),
		"supplier_bin":     textCell("200000000001"),
		"supplier_name":    textCell("ТОО Ромашка"),
		"region_id":        integerCell(4),
		"year":             integerCell(2025),
		"ref_enstru_code":  textCell("222925.900.000002"),
		"ref_enstru_name":  textCell("формат А4 — Файл-уголок"),
		"ref_units_code":   textCell("796"),
		"quantity":         numberCell(35),
		"amount":           numberCell(unitPrice * 35),
		"unit_price":       numberCell(unitPrice),
	}
}

// unitAnomalyID is the identifier the test rows give an anomaly. The analytics service
// stores a hash; nothing may depend on how it is derived.
func unitAnomalyID(contractID, contractPlanID int64) int64 {
	return 9000000000000 + contractID*10000 + contractPlanID
}

func unitAnomalyRow(contractID, contractPlanID int64, unitPrice float64) map[string]*analyticsv1.Cell {
	row := unitItemRow(contractID, contractPlanID, unitPrice)
	row["id"] = integerCell(unitAnomalyID(contractID, contractPlanID))
	row["fakt_trade_name"] = textCell("Аукцион")
	row["group_avg_unit_price"] = numberCell(120.5)
	row["group_stddev_unit_price"] = numberCell(40.25)
	row["zscore"] = numberCell(-54.125)
	row["zscore_abs"] = numberCell(54.125)
	row["group_size"] = integerCell(7)
	row["contract_date"] = seasonalTimeCell(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC))
	row["trd_buy_id"] = integerCell(70)
	row["trd_buy_number_anno"] = textCell("70-1")
	return row
}

func TestUnitQuantityAnomaliesListSendsFilterScopeOrderAndPage(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		unitQuantityAnomaliesTable: {unitAnomalyRow(20, 1, 10), unitAnomalyRow(21, 5, 2300), unitAnomalyRow(22, 9, 30)},
	}}
	reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

	anomalies, total, err := reads.ListUnitQuantity(t.Context(), indicatormodel.RiskListFilter{
		Years:          []int32{2025},
		Months:         []int32{6, 7},
		TradeMethods:   []string{"Аукцион"},
		RegionIDs:      []int32{4, 7},
		TruCode:        new("2229"),
		CustomerBIN:    new("1000"),
		SupplierSearch: new("ромашка"),
		IDSearch:       new("21"),
		IDSearchID:     new(int64(21)),
		ContractID:     new("21"),
		TenderID:       new("70"),
		SortField:      new("ZSCORE"),
		SortAsc:        new(true),
		Offset:         1,
		Limit:          1,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(3), total, "the total counts every page")
	require.Len(t, anomalies, 1)
	assert.Equal(t, int64(21), anomalies[0].ContractID, "the second row is the page")

	require.Len(t, fake.queries, 2)
	assert.Empty(t, fake.exports, "the evidence of an anomaly is on its own row")
	count, page := fake.queries[0], fake.queries[1]
	assert.True(t, count.GetWithTotal())
	assert.Zero(t, count.GetPage().GetLimit())
	assert.Equal(t, uint32(1), page.GetPage().GetLimit())
	assert.Equal(t, uint64(1), page.GetPage().GetOffset())
	assert.Equal(t, []string{"zscore asc", "zscore_abs desc", "id asc"}, seasonalOrder(page.GetOrderBy()))

	for _, request := range fake.queries {
		assert.Equal(t, "unit_quantity_anomalies", request.GetTable())
		assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())

		where := request.GetWhere()
		require.Len(t, where, 10)
		assert.Equal(t, []int64{2025}, duplicateIntegers(clause(t, where, "year").GetAnyOf()[0]))
		month := clause(t, where, "contract_date").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_MONTH_IN, month.GetOp())
		assert.Equal(t, []int64{6, 7}, duplicateIntegers(month))
		assert.Equal(t, "Аукцион", clause(t, where, "fakt_trade_name").GetAnyOf()[0].GetValues()[0].GetText())
		code := clause(t, where, "ref_enstru_code").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, code.GetOp())
		assert.Equal(t, "2229", code.GetValues()[0].GetText())

		customer := clause(t, where, "customer_name").GetAnyOf()
		require.Len(t, customer, 2)
		assert.Equal(t, "customer_bin", customer[0].GetColumn())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customer[0].GetOp())
		assert.Equal(t, "1000", customer[1].GetValues()[0].GetText())
		supplier := clause(t, where, "supplier_bin").GetAnyOf()
		require.Len(t, supplier, 2)
		assert.Equal(t, "ромашка", supplier[0].GetValues()[0].GetText())

		// The contract search, and the identifier search as a number and as
		// the start of one: the last two also accept a contract's identifier.
		contracts := clausesOn(where, "contract_id")
		require.Len(t, contracts, 3)
		require.Len(t, contracts[0].GetAnyOf(), 1)
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, contracts[0].GetAnyOf()[0].GetOp())
		assert.Equal(t, []int64{21}, duplicateIntegers(contracts[0].GetAnyOf()[0]))
		ids := clausesOn(where, "id")
		require.Len(t, ids, 2)
		assert.Same(t, contracts[1], ids[0])
		assert.Same(t, contracts[2], ids[1])
		exact := ids[0].GetAnyOf()
		require.Len(t, exact, 2)
		assert.Equal(t, []string{"id", "contract_id"}, []string{exact[0].GetColumn(), exact[1].GetColumn()})
		for _, each := range exact {
			assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, each.GetOp())
			assert.Equal(t, []int64{21}, duplicateIntegers(each))
		}
		prefix := ids[1].GetAnyOf()
		require.Len(t, prefix, 2)
		assert.Equal(t, []string{"id", "contract_id"}, []string{prefix[0].GetColumn(), prefix[1].GetColumn()})
		for _, each := range prefix {
			assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, each.GetOp())
			assert.Equal(t, "21", each.GetValues()[0].GetText())
		}

		tender := clause(t, where, "trd_buy_id").GetAnyOf()
		require.Len(t, tender, 2, "a numeric tender search matches the number prefix or the exact identifier")
		assert.Equal(t, "trd_buy_number_anno", tender[0].GetColumn())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, tender[0].GetOp())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, tender[1].GetOp())
		assert.Equal(t, []int64{70}, duplicateIntegers(tender[1]))

		assert.Empty(t, clausesOn(where, "region_id"), "regions travel in the scope only")
	}
}

func TestUnitQuantityAnomaliesIdentifierSearch(t *testing.T) {
	t.Parallel()

	t.Run("text that is not a number is searched as a prefix only", func(t *testing.T) {
		t.Parallel()
		clauses, matches := unitQuantityAnomaliesClauses(indicatormodel.RiskListFilter{IDSearch: new("21a")})
		require.True(t, matches)
		require.Len(t, clauses, 1)
		prefix := clauses[0].GetAnyOf()
		require.Len(t, prefix, 2)
		assert.Equal(t, "id", prefix[0].GetColumn())
		assert.Equal(t, "contract_id", prefix[1].GetColumn())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, prefix[1].GetOp())
		assert.Equal(t, "21a", prefix[1].GetValues()[0].GetText())
	})

	t.Run("a number alone is an exact identifier of an anomaly or a contract", func(t *testing.T) {
		t.Parallel()
		clauses, matches := unitQuantityAnomaliesClauses(indicatormodel.RiskListFilter{IDSearchID: new(int64(24130550))})
		require.True(t, matches)
		require.Len(t, clauses, 1)
		exact := clauses[0].GetAnyOf()
		require.Len(t, exact, 2)
		assert.Equal(t, "id", exact[0].GetColumn())
		assert.Equal(t, "contract_id", exact[1].GetColumn())
		for _, each := range exact {
			assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, each.GetOp())
			assert.Equal(t, []int64{24130550}, duplicateIntegers(each))
		}
	})

	t.Run("a contract search that is not a number matches nothing", func(t *testing.T) {
		t.Parallel()
		fake := &tablesFake{tables: map[string]tableRows{unitQuantityAnomaliesTable: {unitAnomalyRow(21, 5, 2300)}}}
		anomalies, total, err := newTablesClient(t, fake).UnitQuantityAnomaliesReads().ListUnitQuantity(
			t.Context(), indicatormodel.RiskListFilter{ContractID: new("21a"), Limit: 10})
		require.NoError(t, err)
		assert.NotNil(t, anomalies)
		assert.Empty(t, anomalies)
		assert.Zero(t, total)
		assert.Empty(t, fake.queries)
	})
}

func TestUnitQuantityAnomaliesListMapsEveryField(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		unitQuantityAnomaliesTable: {unitAnomalyRow(21, 5, 2300), {}},
	}}
	reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

	anomalies, total, err := reads.ListUnitQuantity(t.Context(), indicatormodel.RiskListFilter{Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, anomalies, 2)

	full := anomalies[0]
	assert.Equal(t, unitAnomalyID(21, 5), full.ID)
	assert.Equal(t, int64(21), full.ContractID)
	assert.Equal(t, int64(5), full.ContractPlanID)
	assert.Equal(t, indicatormodel.CompanyIdentity{BIN: "100000000021", Name: "Акимат"}, full.Customer,
		"only the Russian short name is stored")
	assert.Equal(t, indicatormodel.CompanyIdentity{BIN: "200000000001", Name: "ТОО Ромашка"}, full.Supplier)
	assert.Equal(t, int32(2025), full.Year)
	assert.Equal(t, int32(4), full.RegionID)
	assert.Equal(t, "222925.900.000002", full.RefEnstruCode)
	require.NotNil(t, full.RefEnstruName)
	assert.Equal(t, "формат А4 — Файл-уголок", *full.RefEnstruName)
	assert.Equal(t, "796", full.RefUnitsCode)
	assert.InDelta(t, 35, full.Quantity, 0)
	assert.InDelta(t, 80500, full.Amount, 0)
	assert.InDelta(t, 2300, full.UnitPrice, 0)
	assert.InDelta(t, 120.5, full.GroupAvgUnitPrice, 0)
	assert.InDelta(t, 40.25, full.GroupStddevUnitPrice, 0)
	assert.InDelta(t, -54.125, full.Zscore, 0, "the signed score, not the one the default order uses")
	assert.Equal(t, int32(7), full.GroupSize)
	assert.JSONEq(t, `{"contract_id": 21, "contract_plan_id": 5, "ref_enstru_code": "222925.900.000002",
		"ref_enstru_name": "формат А4 — Файл-уголок", "ref_units_code": "796",
		"plan_quantity": 35, "plan_price": 2300, "plan_sum": 80500}`, string(full.Evidence),
		"the evidence is the anomalous item itself")

	missing := anomalies[1]
	assert.Nil(t, missing.RefEnstruName)
	assert.JSONEq(t, `{"contract_id": 0, "contract_plan_id": 0, "ref_enstru_code": "", "ref_enstru_name": "",
		"ref_units_code": "", "plan_quantity": 0, "plan_price": 0, "plan_sum": 0}`, string(missing.Evidence))
	assert.Equal(t, indicatormodel.UnitQuantityAnomaly{Evidence: missing.Evidence}, missing)

	require.Len(t, fake.queries, 2)
	for _, request := range fake.queries {
		assert.True(t, request.GetScope().GetAllRegions(), "an empty region list is every region")
		assert.Empty(t, request.GetWhere())
	}
	assert.Equal(t, []string{"zscore_abs desc", "id asc"}, seasonalOrder(fake.queries[1].GetOrderBy()),
		"the identifier breaks the last ties")
}

func TestUnitQuantityAnomaliesSortFields(t *testing.T) {
	t.Parallel()
	defaults := []string{"zscore_abs desc", "id asc"}
	cases := []struct {
		field     string
		ascending bool
		want      []string
	}{
		{"ID", true, []string{"id asc", "zscore_abs desc"}},
		{"ID", false, []string{"id desc", "zscore_abs desc"}},
		{"REF_ENSTRU_CODE", true, append([]string{"ref_enstru_code asc"}, defaults...)},
		{"QUANTITY", false, append([]string{"quantity desc"}, defaults...)},
		{"UNIT_PRICE", true, append([]string{"unit_price asc"}, defaults...)},
		{"GROUP_AVG_UNIT_PRICE", false, append([]string{"group_avg_unit_price desc"}, defaults...)},
		{"ZSCORE", false, append([]string{"zscore desc"}, defaults...)},
		{"GROUP_SIZE", true, append([]string{"group_size asc"}, defaults...)},
		{"YEAR", false, append([]string{"year desc"}, defaults...)},
		{"REGION", true, append([]string{"region_id asc"}, defaults...)},
		{"UNKNOWN", true, defaults},
	}
	for _, test := range cases {
		filter := indicatormodel.RiskListFilter{SortField: &test.field, SortAsc: &test.ascending}
		orders := seasonalRiskOrder(filter, unitQuantityAnomaliesSortable, order("zscore_abs", true), order("id", false))
		assert.Equal(t, test.want, seasonalOrder(orders), "%s ascending=%t", test.field, test.ascending)
	}
}

// unitComparisonFake answers the anomaly lookup with target and every read of
// the comparison table with group, which must be in the order the adapter
// asks for: The analytics service sorts, the fake does not.
func unitComparisonFake(target map[string]*analyticsv1.Cell, group tableRows) *tablesFake {
	return &tablesFake{answer: func(request *analyticsv1.QueryRequest) tableRows {
		if request.GetTable() == unitQuantityAnomaliesTable {
			if target == nil {
				return nil
			}
			return tableRows{target}
		}
		return group
	}}
}

func TestUnitQuantityComparisonSendsTheLookupTheCountAndTheWindow(t *testing.T) {
	t.Parallel()
	target := unitAnomalyRow(21, 5, 2300)
	group := tableRows{unitItemRow(21, 5, 2300), unitItemRow(30, 1, 100), unitItemRow(31, 2, 90)}
	fake := unitComparisonFake(target, group)
	reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

	anomaly, positions, total, err := reads.GetUnitQuantityComparison(
		t.Context(), unitAnomalyID(21, 5), 3, 50, []int32{4, 7})
	require.NoError(t, err)
	assert.Equal(t, int64(21), anomaly.ContractID)
	assert.Equal(t, int64(3), total, "a restricted caller counts the items of its regions")
	assert.Empty(t, positions, "the third page of three items is empty")

	require.Len(t, fake.queries, 3)
	lookup, count, window := fake.queries[0], fake.queries[1], fake.queries[2]
	for _, request := range fake.queries {
		assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
		assert.False(t, request.GetScope().GetAllRegions())
		assert.Empty(t, clausesOn(request.GetWhere(), "region_id"), "regions travel in the scope only")
	}

	assert.Equal(t, "unit_quantity_anomalies", lookup.GetTable())
	require.Len(t, lookup.GetWhere(), 1, "the anomaly is looked up by its identifier alone")
	require.Len(t, lookup.GetWhere()[0].GetAnyOf(), 1)
	identifier := lookup.GetWhere()[0].GetAnyOf()[0]
	assert.Equal(t, "id", identifier.GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, identifier.GetOp())
	assert.Equal(t, []int64{unitAnomalyID(21, 5)}, duplicateIntegers(identifier))
	assert.Equal(t, uint32(1), lookup.GetPage().GetLimit())
	assert.Zero(t, lookup.GetPage().GetOffset())

	for _, request := range []*analyticsv1.QueryRequest{count, window} {
		assert.Equal(t, "unit_quantity_anomalies_items", request.GetTable())
		where := request.GetWhere()
		require.Len(t, where, 3, "the group is the catalogue code, the unit, and the year")
		code := clause(t, where, "ref_enstru_code").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, code.GetOp())
		assert.Equal(t, "222925.900.000002", code.GetValues()[0].GetText())
		unit := clause(t, where, "ref_units_code").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, unit.GetOp())
		assert.Equal(t, "796", unit.GetValues()[0].GetText())
		year := clause(t, where, "year").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, year.GetOp())
		assert.Equal(t, []int64{2025}, duplicateIntegers(year))
	}
	assert.True(t, count.GetWithTotal())
	assert.Zero(t, count.GetPage().GetLimit())

	assert.Equal(t, []string{"unit_price desc", "contract_plan_id asc", "contract_id asc"}, seasonalOrder(window.GetOrderBy()))
	assert.Equal(t, uint32(51), window.GetPage().GetLimit(), "one row more than the page, in case the anomaly is in it")
	assert.Equal(t, uint64(99), window.GetPage().GetOffset(), "one row before the page, in case the anomaly is after it")
}

func TestUnitQuantityComparisonOfEveryRegionUsesTheStoredGroupSize(t *testing.T) {
	t.Parallel()
	group := tableRows{unitItemRow(21, 5, 2300), unitItemRow(30, 1, 100)}
	fake := unitComparisonFake(unitAnomalyRow(21, 5, 2300), group)
	reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

	_, positions, total, err := reads.GetUnitQuantityComparison(t.Context(), unitAnomalyID(21, 5), 1, 100, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(7), total, "the group size stored with the anomaly")
	assert.Len(t, positions, 2)

	require.Len(t, fake.queries, 2, "the lookup and the window, without a count")
	for _, request := range fake.queries {
		assert.True(t, request.GetScope().GetAllRegions())
	}
	assert.Equal(t, uint32(101), fake.queries[1].GetPage().GetLimit())
	assert.Zero(t, fake.queries[1].GetPage().GetOffset())
}

func TestUnitQuantityComparisonMapsTheAnomalyAndEveryPosition(t *testing.T) {
	t.Parallel()
	// The anomalous item is the cheapest: it sorts last and is shown first.
	group := tableRows{unitItemRow(30, 1, 100), {}, unitItemRow(21, 5, 0.5)}
	fake := unitComparisonFake(unitAnomalyRow(21, 5, 0.5), group)
	reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

	anomaly, positions, _, err := reads.GetUnitQuantityComparison(t.Context(), unitAnomalyID(21, 5), 1, 100, nil)
	require.NoError(t, err)

	assert.Equal(t, unitAnomalyID(21, 5), anomaly.ID)
	assert.Equal(t, int64(5), anomaly.ContractPlanID)
	assert.InDelta(t, -54.125, anomaly.Zscore, 0)
	assert.InDelta(t, 120.5, anomaly.GroupAvgUnitPrice, 0)
	assert.InDelta(t, 40.25, anomaly.GroupStddevUnitPrice, 0)
	assert.Equal(t, int32(7), anomaly.GroupSize)
	assert.NotEmpty(t, anomaly.Evidence)

	require.Len(t, positions, 3)
	assert.Equal(t, indicatormodel.UnitQuantityComparisonPosition{
		ContractID: 21, ContractPlanID: 5,
		Customer: indicatormodel.CompanyIdentity{BIN: "100000000021", Name: "Акимат"},
		Supplier: indicatormodel.CompanyIdentity{BIN: "200000000001", Name: "ТОО Ромашка"},
		RegionID: 4, Year: 2025, RefEnstruCode: "222925.900.000002", RefEnstruName: "формат А4 — Файл-уголок",
		RefUnitsCode: "796", Quantity: 35, Amount: 17.5, UnitPrice: 0.5, Suspicious: true,
	}, positions[0], "the anomalous item comes first, marked")
	assert.Equal(t, indicatormodel.UnitQuantityComparisonPosition{
		ContractID: 30, ContractPlanID: 1,
		Customer: indicatormodel.CompanyIdentity{BIN: "100000000030", Name: "Акимат"},
		Supplier: indicatormodel.CompanyIdentity{BIN: "200000000001", Name: "ТОО Ромашка"},
		RegionID: 4, Year: 2025, RefEnstruCode: "222925.900.000002", RefEnstruName: "формат А4 — Файл-уголок",
		RefUnitsCode: "796", Quantity: 35, Amount: 3500, UnitPrice: 100,
	}, positions[1])
	assert.Equal(t, indicatormodel.UnitQuantityComparisonPosition{}, positions[2], "missing values are empty")
}

func TestUnitQuantityComparisonPagesLikeTheAnomalyFirstThenTheOthers(t *testing.T) {
	t.Parallel()
	// Seven items in the order the analytics service returns them: the highest unit price
	// first, then by item and contract, with ties on the price and the item.
	type key struct{ contractID, contractPlanID int64 }
	ordered := []struct {
		key
		unitPrice float64
	}{
		{key{40, 7}, 900}, {key{41, 3}, 500}, {key{42, 3}, 500}, {key{39, 4}, 500},
		{key{43, 1}, 20}, {key{44, 2}, 20}, {key{45, 9}, 1},
	}
	group := make(tableRows, 0, len(ordered))
	for _, item := range ordered {
		group = append(group, unitItemRow(item.contractID, item.contractPlanID, item.unitPrice))
	}

	for rank, target := range ordered {
		// What PostgreSQL pages over: the anomalous item, then the others.
		sequence := []key{target.key}
		for position, item := range ordered {
			if position != rank {
				sequence = append(sequence, item.key)
			}
		}
		fake := unitComparisonFake(unitAnomalyRow(target.contractID, target.contractPlanID, target.unitPrice), group)
		reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

		for limit := int32(1); limit <= int32(len(ordered))+1; limit++ {
			for page := int32(1); (page-2)*limit < int32(len(ordered)); page++ {
				start := min(int((page-1)*limit), len(sequence))
				want := sequence[start:min(start+int(limit), len(sequence))]

				_, positions, _, err := reads.GetUnitQuantityComparison(
					t.Context(), unitAnomalyID(target.contractID, target.contractPlanID), page, limit, nil)
				require.NoError(t, err)
				got := make([]key, 0, len(positions))
				for position, item := range positions {
					got = append(got, key{item.ContractID, item.ContractPlanID})
					assert.Equal(t, item.ContractID == target.contractID && item.ContractPlanID == target.contractPlanID,
						item.Suspicious, "rank %d limit %d page %d position %d", rank, limit, page, position)
				}
				assert.Equal(t, want, got, "anomaly at rank %d, limit %d, page %d", rank, limit, page)
			}
		}
	}
}

func TestUnitQuantityComparisonReadsAWindowLargerThanAnalyticsAllows(t *testing.T) {
	t.Parallel()
	group := make(tableRows, 0, 1500)
	for position := range 1500 {
		group = append(group, unitItemRow(int64(100+position), int64(position+1), float64(5000-position)))
	}
	fake := unitComparisonFake(unitAnomalyRow(100+1200, 1201, 5000-1200), group)
	reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

	_, positions, _, err := reads.GetUnitQuantityComparison(t.Context(), unitAnomalyID(1300, 1201), 1, 1000, nil)
	require.NoError(t, err)
	require.Len(t, positions, 1000)
	assert.True(t, positions[0].Suspicious)
	assert.Equal(t, int64(100), positions[1].ContractID)
	assert.Equal(t, int64(100+998), positions[999].ContractID)

	require.Len(t, fake.queries, 3, "the lookup and a window of 1001 rows in two pages")
	assert.Equal(t, uint32(1000), fake.queries[1].GetPage().GetLimit())
	assert.Equal(t, uint32(1), fake.queries[2].GetPage().GetLimit())
	assert.Equal(t, uint64(1000), fake.queries[2].GetPage().GetOffset())
}

func TestUnitQuantityComparisonOfAnUnknownAnomalyIsNotFound(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		anomalyID   int64
		regionIDs   []int32
		wantQueries int
	}{
		{"no such anomaly in the caller's regions", unitAnomalyID(21, 5), []int32{7}, 1},
		{"an identifier no anomaly has", 4081, nil, 1},
		{"a caller without any region", unitAnomalyID(21, 5), []int32{}, 0},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fake := unitComparisonFake(nil, tableRows{unitItemRow(21, 5, 2300)})
			reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

			anomaly, positions, total, err := reads.GetUnitQuantityComparison(
				t.Context(), test.anomalyID, 1, 100, test.regionIDs)
			require.ErrorIs(t, err, indicatormodel.ErrRiskIndicatorNotFound)
			assert.Equal(t, indicatormodel.UnitQuantityAnomaly{}, anomaly)
			assert.Nil(t, positions)
			assert.Zero(t, total)
			assert.Len(t, fake.queries, test.wantQueries)
		})
	}
}

func TestUnitQuantityComparisonWithoutAPageSizeReturnsNoPositions(t *testing.T) {
	t.Parallel()
	fake := unitComparisonFake(unitAnomalyRow(21, 5, 2300), tableRows{unitItemRow(21, 5, 2300)})
	reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

	anomaly, positions, total, err := reads.GetUnitQuantityComparison(t.Context(), unitAnomalyID(21, 5), 0, 0, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(21), anomaly.ContractID)
	assert.Equal(t, int64(7), total)
	assert.NotNil(t, positions)
	assert.Empty(t, positions)
	assert.Len(t, fake.queries, 1, "only the lookup")
}

func TestUnitQuantityAnomaliesYearsTradeMethodsAndLastUpdated(t *testing.T) {
	t.Parallel()
	publishedAt := time.Date(2026, 9, 5, 3, 0, 0, 0, time.UTC)
	fake := &tablesFake{
		publishedAt: timestamppb.New(publishedAt),
		answer: func(request *analyticsv1.QueryRequest) tableRows {
			if request.GetColumns()[0] == "year" {
				return tableRows{{"year": integerCell(2025)}, {"year": integerCell(2024)}}
			}
			return tableRows{{"fakt_trade_name": textCell("")}, {"fakt_trade_name": textCell("Аукцион")}}
		},
	}
	reads := newTablesClient(t, fake).UnitQuantityAnomaliesReads()

	years, err := reads.ListYears(t.Context(), indicatormodel.KeyUnitQuantityAnomalies)
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2024}, years)
	methods, err := reads.ListTradeMethods(t.Context(), indicatormodel.KeyUnitQuantityAnomalies)
	require.NoError(t, err)
	assert.Equal(t, []string{"Аукцион"}, methods, "blank names are left out")

	require.Len(t, fake.queries, 2)
	for position, column := range []string{"year", "fakt_trade_name"} {
		request := fake.queries[position]
		assert.Equal(t, "unit_quantity_anomalies", request.GetTable())
		assert.True(t, request.GetScope().GetAllRegions(), "which values exist does not depend on the user")
		assert.True(t, request.GetDistinct())
		assert.Equal(t, []string{column}, request.GetColumns())
	}
	assert.Equal(t, []string{"year desc"}, seasonalOrder(fake.queries[0].GetOrderBy()))
	assert.Equal(t, []string{"fakt_trade_name asc"}, seasonalOrder(fake.queries[1].GetOrderBy()))

	updatedAt, err := reads.LastUpdated(t.Context(), indicatormodel.KeyUnitQuantityAnomalies)
	require.NoError(t, err)
	require.NotNil(t, updatedAt)
	assert.True(t, publishedAt.Equal(*updatedAt))

	unpublished := newTablesClient(t, &tablesFake{}).UnitQuantityAnomaliesReads()
	updatedAt, err = unpublished.LastUpdated(t.Context(), indicatormodel.KeyUnitQuantityAnomalies)
	require.NoError(t, err)
	assert.Nil(t, updatedAt)
}
