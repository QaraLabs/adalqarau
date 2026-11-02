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

// duplicateGroupRow is a group whose identifier is a hundred times its
// contract's plus its first item's, so tests can tell rows apart by it.
func duplicateGroupRow(contractID, groupPlanID int64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"id":                  integerCell(contractID*100 + groupPlanID),
		"contract_id":         integerCell(contractID),
		"group_plan_id":       integerCell(groupPlanID),
		"customer_bin":        textCell("100000000001"),
		"customer_name":       textCell("Акимат"),
		"supplier_bin":        textCell("200000000001"),
		"supplier_name":       textCell("ТОО Ромашка"),
		"year":                integerCell(2025),
		"region_id":           integerCell(4),
		"fakt_trade_name":     textCell("Аукцион"),
		"ref_enstru_code":     textCell("331319.100.000001"),
		"ref_enstru_name":     textCell("Услуги связи — мини АТС"),
		"ref_units_code":      textCell("5114"),
		"duplicate_sum":       numberCell(810000.5),
		"duplicate_count":     integerCell(2),
		"contract_count":      integerCell(1),
		"duplicate_price":     numberCell(405000.25),
		"contract_date":       seasonalTimeCell(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC)),
		"trd_buy_id":          integerCell(70),
		"trd_buy_number_anno": textCell("70-1"),
	}
}

func duplicateItemRow(contractID, groupPlanID, contractPlanID int64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"contract_id":            integerCell(contractID),
		"group_plan_id":          integerCell(groupPlanID),
		"contract_plan_id":       integerCell(contractPlanID),
		"region_id":              integerCell(4),
		"ref_enstru_code":        textCell("331319.100.000001"),
		"ref_enstru_name":        textCell("Услуги связи — мини АТС"),
		"ref_units_code":         textCell("5114"),
		"normalized_description": textCell("услуги связи мини атс"),
		"plan_price":             numberCell(405000.25),
		"plan_quantity":          numberCell(1.5),
		"plan_sum":               numberCell(607500.375),
	}
}

func duplicateIntegers(condition *analyticsv1.Condition) []int64 {
	values := make([]int64, 0, len(condition.GetValues()))
	for _, value := range condition.GetValues() {
		values = append(values, value.GetInteger())
	}
	return values
}

func TestDuplicatePlanCostsListSendsFilterScopeOrderAndPage(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		duplicatePlanCostsTable: {duplicateGroupRow(20, 1), duplicateGroupRow(21, 5), duplicateGroupRow(22, 9)},
	}}
	reads := newTablesClient(t, fake).DuplicatePlanCostsReads()

	costs, total, err := reads.ListDuplicate(t.Context(), indicatormodel.RiskListFilter{
		Years:          []int32{2025},
		Months:         []int32{6, 7},
		TradeMethods:   []string{"Аукцион"},
		RegionIDs:      []int32{4, 7},
		TruCode:        new("3313"),
		CustomerSearch: new("акимат"),
		SupplierBIN:    new("2000"),
		IDSearch:       new("210"),
		ContractID:     new("21"),
		TenderID:       new("70"),
		SortField:      new("DUPLICATE_SUM"),
		SortAsc:        new(false),
		Offset:         1,
		Limit:          1,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(3), total, "the total counts every page")
	require.Len(t, costs, 1)
	assert.Equal(t, int64(2105), costs[0].ID, "the second row is the page")

	require.Len(t, fake.queries, 2)
	count, page := fake.queries[0], fake.queries[1]
	assert.True(t, count.GetWithTotal())
	assert.Zero(t, count.GetPage().GetLimit())
	assert.Equal(t, uint32(1), page.GetPage().GetLimit())
	assert.Equal(t, uint64(1), page.GetPage().GetOffset())
	assert.Equal(t, []string{"duplicate_sum desc", "duplicate_count desc", "id asc"}, seasonalOrder(page.GetOrderBy()))

	for _, request := range fake.queries {
		assert.Equal(t, "duplicate_plan_costs", request.GetTable())
		assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())

		where := request.GetWhere()
		require.Len(t, where, 9)
		assert.Equal(t, []int64{2025}, duplicateIntegers(clause(t, where, "year").GetAnyOf()[0]))
		month := clause(t, where, "contract_date").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_MONTH_IN, month.GetOp())
		assert.Equal(t, []int64{6, 7}, duplicateIntegers(month))
		assert.Equal(t, "Аукцион", clause(t, where, "fakt_trade_name").GetAnyOf()[0].GetValues()[0].GetText())
		code := clause(t, where, "ref_enstru_code").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, code.GetOp())
		assert.Equal(t, "3313", code.GetValues()[0].GetText())

		customer := clause(t, where, "customer_name").GetAnyOf()
		require.Len(t, customer, 2)
		assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customer[1].GetOp())
		assert.Equal(t, "акимат", customer[1].GetValues()[0].GetText())
		supplier := clause(t, where, "supplier_name").GetAnyOf()
		require.Len(t, supplier, 2)
		assert.Equal(t, "supplier_bin", supplier[0].GetColumn())
		assert.Equal(t, "2000", supplier[0].GetValues()[0].GetText())

		contract := clause(t, where, "contract_id").GetAnyOf()
		require.Len(t, contract, 1)
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, contract[0].GetOp())
		assert.Equal(t, []int64{21}, duplicateIntegers(contract[0]))
		id := clause(t, where, "id").GetAnyOf()
		require.Len(t, id, 1, "the identifier search is a prefix of its decimal text")
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, id[0].GetOp())
		assert.Equal(t, "210", id[0].GetValues()[0].GetText())

		tender := clause(t, where, "trd_buy_id").GetAnyOf()
		require.Len(t, tender, 2, "a numeric tender search matches the number prefix or the exact identifier")
		assert.Equal(t, "trd_buy_number_anno", tender[0].GetColumn())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, tender[0].GetOp())
		assert.Equal(t, "70", tender[0].GetValues()[0].GetText())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, tender[1].GetOp())
		assert.Equal(t, []int64{70}, duplicateIntegers(tender[1]))

		assert.Empty(t, clausesOn(where, "region_id"), "regions travel in the scope only")
	}

	require.Len(t, fake.exports, 1, "the items of the page are read once")
	items := fake.exports[0]
	assert.Equal(t, "duplicate_plan_costs_items", items.GetTable())
	assert.Equal(t, []int32{4, 7}, items.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, items.GetWhere(), 2)
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, clause(t, items.GetWhere(), "contract_id").GetAnyOf()[0].GetOp())
	assert.Equal(t, []int64{21}, duplicateIntegers(clause(t, items.GetWhere(), "contract_id").GetAnyOf()[0]))
	assert.Equal(t, []int64{5}, duplicateIntegers(clause(t, items.GetWhere(), "group_plan_id").GetAnyOf()[0]))
	assert.Empty(t, items.GetOrderBy(), "the table's key is the item order")
}

func TestDuplicatePlanCostsListMapsEveryFieldAndItsItems(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		duplicatePlanCostsTable: {duplicateGroupRow(21, 5), duplicateGroupRow(22, 9), {}},
		duplicatePlanCostsItemsTable: {
			duplicateItemRow(21, 5, 5),
			duplicateItemRow(21, 5, 6),
			// Another group of a contract on the page, which the two
			// conditions also select.
			duplicateItemRow(21, 9, 9),
			{"contract_id": integerCell(22), "group_plan_id": integerCell(9)},
		},
	}}
	reads := newTablesClient(t, fake).DuplicatePlanCostsReads()

	costs, total, err := reads.ListDuplicate(t.Context(), indicatormodel.RiskListFilter{Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	require.Len(t, costs, 3)

	full := costs[0]
	assert.Equal(t, int64(2105), full.ID)
	assert.Equal(t, indicatormodel.CompanyIdentity{BIN: "100000000001", Name: "Акимат"}, full.Customer,
		"only the Russian short name is stored")
	assert.Equal(t, indicatormodel.CompanyIdentity{BIN: "200000000001", Name: "ТОО Ромашка"}, full.Supplier)
	assert.Equal(t, int32(2025), full.Year)
	assert.Equal(t, int32(4), full.RegionID)
	assert.Equal(t, "331319.100.000001", full.RefEnstruCode)
	require.NotNil(t, full.RefEnstruName)
	assert.Equal(t, "Услуги связи — мини АТС", *full.RefEnstruName)
	assert.Equal(t, "5114", full.RefUnitsCode)
	assert.InDelta(t, 810000.5, full.DuplicateSum, 0)
	assert.Equal(t, int32(2), full.DuplicateCount)
	item := `{"contract_id": 21, "contract_plan_id": %d, "ref_enstru_code": "331319.100.000001",
		"ref_enstru_name": "Услуги связи — мини АТС", "ref_units_code": "5114",
		"normalized_description": "услуги связи мини атс",
		"plan_price": 405000.25, "plan_quantity": 1.5, "plan_sum": 607500.375}`
	assert.JSONEq(t, "["+fmt.Sprintf(item, 5)+","+fmt.Sprintf(item, 6)+"]", string(full.Evidence),
		"the items of the group only, in item order")

	assert.JSONEq(t, `[{"contract_id": 22, "contract_plan_id": 0, "ref_enstru_code": "", "ref_enstru_name": "",
		"ref_units_code": "", "plan_price": 0, "plan_quantity": 0, "plan_sum": 0}]`, string(costs[1].Evidence),
		"missing values of an item are empty")

	missing := costs[2]
	assert.Nil(t, missing.RefEnstruName)
	assert.JSONEq(t, `[]`, string(missing.Evidence), "a group without items has an empty list, not null")
	assert.Equal(t, indicatormodel.DuplicatePlanCost{Evidence: missing.Evidence}, missing)

	require.Len(t, fake.exports, 1)
	assert.Equal(t, []int64{21, 22, 0}, duplicateIntegers(clause(t, fake.exports[0].GetWhere(), "contract_id").GetAnyOf()[0]))
	assert.Equal(t, []int64{5, 9, 0}, duplicateIntegers(clause(t, fake.exports[0].GetWhere(), "group_plan_id").GetAnyOf()[0]))
}

func TestDuplicatePlanCostsListKeepsAnEmptyNameApartFromAMissingOne(t *testing.T) {
	t.Parallel()
	row := duplicateGroupRow(21, 5)
	row["ref_enstru_name"] = textCell("")
	fake := &tablesFake{tables: map[string]tableRows{duplicatePlanCostsTable: {row}}}

	costs, _, err := newTablesClient(t, fake).DuplicatePlanCostsReads().ListDuplicate(
		t.Context(), indicatormodel.RiskListFilter{Limit: 10})
	require.NoError(t, err)
	require.Len(t, costs, 1)
	require.NotNil(t, costs[0].RefEnstruName, "PostgreSQL stored an empty name, not a missing one")
	assert.Empty(t, *costs[0].RefEnstruName)
}

func TestDuplicatePlanCostsListReadsEveryRegionForAnUnrestrictedUser(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{}
	costs, total, err := newTablesClient(t, fake).DuplicatePlanCostsReads().ListDuplicate(
		t.Context(), indicatormodel.RiskListFilter{Limit: 10})
	require.NoError(t, err)
	assert.Zero(t, total)
	assert.NotNil(t, costs)
	assert.Empty(t, costs)

	require.Len(t, fake.queries, 2)
	for _, request := range fake.queries {
		assert.True(t, request.GetScope().GetAllRegions())
		assert.Empty(t, request.GetWhere())
	}
	assert.Equal(t, []string{"duplicate_count desc", "duplicate_sum desc", "id asc"},
		seasonalOrder(fake.queries[1].GetOrderBy()), "the identifier breaks the last ties")
	assert.Empty(t, fake.exports, "no items are read for an empty page")
}

func TestDuplicatePlanCostsListAsksNothingWhenTheFilterCannotMatch(t *testing.T) {
	t.Parallel()
	cases := map[string]indicatormodel.RiskListFilter{
		"contract that is not a number":    {ContractID: new("abc")},
		"contract with a leading zero":     {ContractID: new("021")},
		"contract number beyond any range": {ContractID: new("99999999999999999999")},
	}
	for name, filter := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fake := &tablesFake{tables: map[string]tableRows{duplicatePlanCostsTable: {duplicateGroupRow(21, 5)}}}
			filter.Limit = 10
			costs, total, err := newTablesClient(t, fake).DuplicatePlanCostsReads().ListDuplicate(t.Context(), filter)
			require.NoError(t, err)
			assert.NotNil(t, costs)
			assert.Empty(t, costs)
			assert.Zero(t, total)
			assert.Empty(t, fake.queries)
			assert.Empty(t, fake.exports)
		})
	}
}

func TestDuplicatePlanCostsTenderSearchThatIsNotANumberMatchesTheAnnouncementOnly(t *testing.T) {
	t.Parallel()
	clauses, matches := duplicatePlanCostsClauses(indicatormodel.RiskListFilter{TenderID: new("70-ОК")})
	require.True(t, matches)
	require.Len(t, clauses, 1)
	tender := clauses[0].GetAnyOf()
	require.Len(t, tender, 1)
	assert.Equal(t, "trd_buy_number_anno", tender[0].GetColumn())
	assert.Equal(t, "70-ОК", tender[0].GetValues()[0].GetText())
}

func TestDuplicatePlanCostsSortFields(t *testing.T) {
	t.Parallel()
	defaults := []string{"duplicate_count desc", "duplicate_sum desc", "id asc"}
	cases := []struct {
		field     string
		ascending bool
		want      []string
	}{
		{"ID", true, []string{"id asc", "duplicate_count desc", "duplicate_sum desc"}},
		{"ID", false, []string{"id desc", "duplicate_count desc", "duplicate_sum desc"}},
		{"REF_ENSTRU_CODE", true, append([]string{"ref_enstru_code asc"}, defaults...)},
		{"DUPLICATE_PRICE", false, append([]string{"duplicate_price desc"}, defaults...)},
		{"DUPLICATE_COUNT", true, []string{"duplicate_count asc", "duplicate_sum desc", "id asc"}},
		{"DUPLICATE_SUM", true, []string{"duplicate_sum asc", "duplicate_count desc", "id asc"}},
		{"YEAR", false, append([]string{"year desc"}, defaults...)},
		{"REGION", true, append([]string{"region_id asc"}, defaults...)},
		{"UNKNOWN", true, defaults},
	}
	for _, test := range cases {
		filter := indicatormodel.RiskListFilter{SortField: &test.field, SortAsc: &test.ascending}
		orders := seasonalRiskOrder(filter, duplicatePlanCostsSortable,
			order("duplicate_count", true), order("duplicate_sum", true), order("id", false))
		assert.Equal(t, test.want, seasonalOrder(orders), "%s ascending=%t", test.field, test.ascending)
	}
}

func TestDuplicatePlanCostsYearsTradeMethodsAndLastUpdated(t *testing.T) {
	t.Parallel()
	publishedAt := time.Date(2026, 9, 5, 3, 0, 0, 0, time.UTC)
	fake := &tablesFake{
		publishedAt: timestamppb.New(publishedAt),
		answer: func(request *analyticsv1.QueryRequest) tableRows {
			if request.GetColumns()[0] == "year" {
				return tableRows{{"year": integerCell(2025)}, {"year": integerCell(2024)}}
			}
			return tableRows{{"fakt_trade_name": textCell(" ")}, {"fakt_trade_name": textCell("Аукцион")}}
		},
	}
	reads := newTablesClient(t, fake).DuplicatePlanCostsReads()

	years, err := reads.ListYears(t.Context(), indicatormodel.KeyDuplicatePlanCosts)
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2024}, years)
	methods, err := reads.ListTradeMethods(t.Context(), indicatormodel.KeyDuplicatePlanCosts)
	require.NoError(t, err)
	assert.Equal(t, []string{"Аукцион"}, methods, "blank names are left out")

	require.Len(t, fake.queries, 2)
	for position, column := range []string{"year", "fakt_trade_name"} {
		request := fake.queries[position]
		assert.Equal(t, "duplicate_plan_costs", request.GetTable())
		assert.True(t, request.GetScope().GetAllRegions(), "which values exist does not depend on the user")
		assert.True(t, request.GetDistinct())
		assert.Equal(t, []string{column}, request.GetColumns())
	}
	assert.Equal(t, []string{"year desc"}, seasonalOrder(fake.queries[0].GetOrderBy()))
	assert.Equal(t, []string{"fakt_trade_name asc"}, seasonalOrder(fake.queries[1].GetOrderBy()))

	updatedAt, err := reads.LastUpdated(t.Context(), indicatormodel.KeyDuplicatePlanCosts)
	require.NoError(t, err)
	require.NotNil(t, updatedAt)
	assert.True(t, publishedAt.Equal(*updatedAt))

	unpublished := newTablesClient(t, &tablesFake{}).DuplicatePlanCostsReads()
	updatedAt, err = unpublished.LastUpdated(t.Context(), indicatormodel.KeyDuplicatePlanCosts)
	require.NoError(t, err)
	assert.Nil(t, updatedAt)
}
