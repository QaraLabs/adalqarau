package analytics

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	seasonalTestKey = "000000000000ff1c0ffee00c0ffee00c"
	seasonalTestID  = int64(4081234567890123)
)

func seasonalTimeCell(at time.Time) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(at)}}
}

func seasonalIntegersCell(values ...int64) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Integers{Integers: &analyticsv1.IntegerList{Values: values}}}
}

func seasonalGroupRow(id int64, key string) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"id":                     integerCell(id),
		"evidence_key":           textCell(key),
		"customer_bin":           textCell("100000000001"),
		"customer_name":          textCell("Акимат"),
		"supplier_bin":           textCell("200000000001"),
		"supplier_name":          textCell("ТОО Ромашка"),
		"year":                   integerCell(2025),
		"region_id":              integerCell(4),
		"fakt_trade_name":        textCell("Аукцион"),
		"total_sum":              numberCell(1000.5),
		"december_sum":           numberCell(900.25),
		"december_share":         numberCell(0.9),
		"average_month_sum":      numberCell(9.11),
		"payment_count":          integerCell(3),
		"december_payment_count": integerCell(2),
		"contract_count":         integerCell(2),
		"contract_ids":           seasonalIntegersCell(77, 78),
		"trd_buy_ids":            seasonalIntegersCell(70),
	}
}

func seasonalPaymentRow(key string, contractID int64, number string, contractSum float64, paidAt time.Time, sum float64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"evidence_key":         textCell(key),
		"contract_id":          integerCell(contractID),
		"contract_number_sys":  textCell(number),
		"contract_payment_sum": numberCell(contractSum),
		"pay_date":             seasonalTimeCell(paidAt),
		"pay_sum":              numberCell(sum),
	}
}

func seasonalOrder(orders []*analyticsv1.Order) []string {
	described := make([]string, 0, len(orders))
	for _, each := range orders {
		direction := "asc"
		if each.GetDirection() == analyticsv1.SortDirection_SORT_DIRECTION_DESC {
			direction = "desc"
		}
		described = append(described, each.GetColumn()+" "+direction)
	}
	return described
}

func TestSeasonalYearEndSpikeListSendsFilterScopeOrderAndPage(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		seasonalYearEndSpikeTable: {
			seasonalGroupRow(1, "1111111111111111aaaaaaaaaaaaaaaa"),
			seasonalGroupRow(seasonalTestID, seasonalTestKey),
			seasonalGroupRow(3, "3333333333333333aaaaaaaaaaaaaaaa"),
		},
	}}
	reads := newTablesClient(t, fake).SeasonalYearEndSpikeReads()

	spikes, total, err := reads.ListSeasonal(t.Context(), indicator.RiskListFilter{
		Years:          []int32{2024, 2025},
		Months:         []int32{3, 12},
		TradeMethods:   []string{"Аукцион", "Конкурс"},
		RegionIDs:      []int32{4, 7},
		CustomerSearch: new("акимат"),
		CustomerBIN:    new("1000"),
		SupplierSearch: new("ромашка"),
		SupplierBIN:    new(""),
		IDSearch:       new("4081"),
		ContractID:     new("77"),
		TenderID:       new("70"),
		SortField:      new("SPIKE_MONTH_SUM"),
		SortAsc:        new(true),
		Offset:         1,
		Limit:          1,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(3), total, "the total counts every page")
	require.Len(t, spikes, 1)
	assert.Equal(t, seasonalTestID, spikes[0].ID, "the second row is the page")

	require.Len(t, fake.queries, 1)
	page := fake.queries[0]
	assert.True(t, page.GetWithTotal())
	assert.Equal(t, uint32(1), page.GetPage().GetLimit())
	assert.Equal(t, uint64(1), page.GetPage().GetOffset())
	assert.Equal(t, []string{"december_sum asc", "december_share desc", "id asc"}, seasonalOrder(page.GetOrderBy()),
		"the sort field comes first and the default order breaks ties, without repeating a column")

	for _, request := range fake.queries {
		assert.Equal(t, "seasonal_year_end_spike", request.GetTable())
		assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
		assert.False(t, request.GetScope().GetAllRegions())

		where := request.GetWhere()
		require.Len(t, where, 7, "the month filter that includes December adds no condition")
		year := clause(t, where, "year").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, year.GetOp())
		assert.Equal(t, []int64{2024, 2025}, []int64{year.GetValues()[0].GetInteger(), year.GetValues()[1].GetInteger()})
		method := clause(t, where, "fakt_trade_name").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, method.GetOp())
		assert.Equal(t, "Конкурс", method.GetValues()[1].GetText())

		customer := clause(t, where, "customer_name").GetAnyOf()
		require.Len(t, customer, 2, "a party is looked for in the BIN and the name")
		assert.Equal(t, "customer_bin", customer[0].GetColumn())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customer[0].GetOp())
		assert.Equal(t, "1000", customer[0].GetValues()[0].GetText(), "a BIN search replaces the free text")
		assert.Equal(t, "1000", customer[1].GetValues()[0].GetText())
		supplier := clause(t, where, "supplier_bin").GetAnyOf()
		require.Len(t, supplier, 2)
		assert.Equal(t, "supplier_name", supplier[1].GetColumn())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, supplier[1].GetOp())
		assert.Equal(t, "ромашка", supplier[1].GetValues()[0].GetText(), "an empty BIN search leaves the free text")

		id := clause(t, where, "id").GetAnyOf()
		require.Len(t, id, 1, "the identifier search is a prefix of its decimal text")
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, id[0].GetOp())
		assert.Equal(t, "4081", id[0].GetValues()[0].GetText())

		contract := clause(t, where, "contract_ids").GetAnyOf()
		require.Len(t, contract, 1)
		assert.Equal(t, analyticsv1.Operator_OPERATOR_HAS_ANY, contract[0].GetOp())
		assert.Equal(t, int64(77), contract[0].GetValues()[0].GetInteger())

		tender := clause(t, where, "trd_buy_ids").GetAnyOf()
		require.Len(t, tender, 2, "a numeric tender search matches the number prefix or the exact identifier")
		assert.Equal(t, "trd_buy_number_annos", tender[0].GetColumn())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, tender[0].GetOp())
		assert.Equal(t, "70", tender[0].GetValues()[0].GetText())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_HAS_ANY, tender[1].GetOp())
		assert.Equal(t, int64(70), tender[1].GetValues()[0].GetInteger())

		assert.Empty(t, clausesOn(where, "region_id"), "regions travel in the scope only")
	}

	require.Len(t, fake.exports, 1, "the payments of the page are read once")
	payments := fake.exports[0]
	assert.Equal(t, "seasonal_year_end_spike_payments", payments.GetTable())
	assert.Equal(t, []int32{4, 7}, payments.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, payments.GetWhere(), 1)
	keys := payments.GetWhere()[0].GetAnyOf()[0]
	assert.Equal(t, "evidence_key", keys.GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, keys.GetOp())
	require.Len(t, keys.GetValues(), 1)
	assert.Equal(t, seasonalTestKey, keys.GetValues()[0].GetText())
	assert.Equal(t, []string{"evidence_key asc", "contract_id asc", "pay_date asc"}, seasonalOrder(payments.GetOrderBy()))
	assert.Equal(t, []string{
		"evidence_key", "contract_id", "contract_number_sys", "contract_payment_sum", "pay_date", "pay_sum",
	}, payments.GetColumns())
}

func TestSeasonalYearEndSpikeListMapsEveryFieldAndItsPayments(t *testing.T) {
	t.Parallel()
	otherKey := "000000000000aa2c0ffee00c0ffee00c"
	fake := &tablesFake{tables: map[string]tableRows{
		seasonalYearEndSpikeTable: {
			seasonalGroupRow(seasonalTestID, seasonalTestKey),
			{"id": integerCell(2722), "evidence_key": textCell(otherKey)},
			{},
		},
		// In the order the analytics service is asked for: by group, contract, and date.
		seasonalYearEndSpikePaymentsTable: {
			seasonalPaymentRow(otherKey, 5, "5-ДГ", 10, time.Date(2025, 12, 1, 6, 0, 0, 0, time.UTC), 10),
			seasonalPaymentRow(seasonalTestKey, 77, "77-ДГ", 300.5, time.Date(2025, 3, 5, 14, 56, 1, 0, time.UTC), 100.25),
			// 20:30 UTC on 30 December is already 31 December in Kazakhstan.
			seasonalPaymentRow(seasonalTestKey, 77, "77-ДГ", 300.5, time.Date(2025, 12, 30, 20, 30, 0, 0, time.UTC), 200.25),
			{"evidence_key": textCell(seasonalTestKey), "contract_id": integerCell(78)},
		},
	}}
	reads := newTablesClient(t, fake).SeasonalYearEndSpikeReads()

	spikes, total, err := reads.ListSeasonal(t.Context(), indicator.RiskListFilter{Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(3), total)
	require.Len(t, spikes, 3)

	full := spikes[0]
	assert.Equal(t, seasonalTestID, full.ID)
	assert.Equal(t, indicator.CompanyIdentity{BIN: "100000000001", Name: "Акимат"}, full.Customer,
		"only the Russian short name is stored")
	assert.Equal(t, indicator.CompanyIdentity{BIN: "200000000001", Name: "ТОО Ромашка"}, full.Supplier)
	assert.Equal(t, int32(2025), full.Year)
	assert.Equal(t, int32(4), full.RegionID)
	assert.InDelta(t, 1000.5, full.TotalSum, 0)
	assert.InDelta(t, 900.25, full.DecemberSum, 0)
	assert.InDelta(t, 0.9, full.DecemberShare, 0)
	assert.Equal(t, int32(2), full.ContractCount)
	assert.JSONEq(t, `[
		{"contract_id": 77, "contract_number_sys": "77-ДГ", "payment_sum": 300.5, "payments": [
			{"sum": 100.25, "date": "2025-03-05T19:56:01+05:00"},
			{"sum": 200.25, "date": "2025-12-31T01:30:00+05:00"}
		]},
		{"contract_id": 78, "contract_number_sys": "", "payment_sum": 0, "payments": [{"sum": 0, "date": ""}]}
	]`, string(full.Evidence))

	assert.Equal(t, int64(2722), spikes[1].ID)
	assert.JSONEq(t, `[{"contract_id": 5, "contract_number_sys": "5-ДГ", "payment_sum": 10, "payments": [
		{"sum": 10, "date": "2025-12-01T11:00:00+05:00"}
	]}]`, string(spikes[1].Evidence))

	missing := spikes[2]
	assert.JSONEq(t, `[]`, string(missing.Evidence), "a group without payments has an empty list, not null")
	assert.Equal(t, indicator.SeasonalYearEndSpikeRecord{Evidence: missing.Evidence}, missing)

	require.Len(t, fake.exports, 1)
	keys := fake.exports[0].GetWhere()[0].GetAnyOf()[0].GetValues()
	require.Len(t, keys, 3)
	assert.Equal(t, otherKey, keys[1].GetText())
}

func TestSeasonalYearEndSpikeListReadsEveryRegionForAnUnrestrictedUser(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{}
	reads := newTablesClient(t, fake).SeasonalYearEndSpikeReads()

	spikes, total, err := reads.ListSeasonal(t.Context(), indicator.RiskListFilter{Limit: 10})
	require.NoError(t, err)
	assert.Zero(t, total)
	assert.NotNil(t, spikes)
	assert.Empty(t, spikes)

	require.Len(t, fake.queries, 1)
	assert.True(t, fake.queries[0].GetWithTotal())
	assert.True(t, fake.queries[0].GetScope().GetAllRegions())
	assert.Empty(t, fake.queries[0].GetWhere())
	assert.Equal(t, []string{"december_share desc", "december_sum desc", "id asc"},
		seasonalOrder(fake.queries[0].GetOrderBy()), "the identifier breaks the last ties")
	assert.Empty(t, fake.exports, "no payments are read for an empty page")
}

func TestSeasonalYearEndSpikeListAsksNothingWhenTheFilterCannotMatch(t *testing.T) {
	t.Parallel()
	cases := map[string]indicator.RiskListFilter{
		"months without December":       {Months: []int32{1, 11}},
		"contract that is not a number": {ContractID: new("77a")},
		"contract with a leading zero":  {ContractID: new("077")},
	}
	for name, filter := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			fake := &tablesFake{tables: map[string]tableRows{
				seasonalYearEndSpikeTable: {seasonalGroupRow(seasonalTestID, seasonalTestKey)},
			}}
			filter.Limit = 10
			spikes, total, err := newTablesClient(t, fake).SeasonalYearEndSpikeReads().ListSeasonal(t.Context(), filter)
			require.NoError(t, err)
			assert.NotNil(t, spikes)
			assert.Empty(t, spikes)
			assert.Zero(t, total)
			assert.Empty(t, fake.queries)
			assert.Empty(t, fake.exports)
		})
	}
}

func TestSeasonalYearEndSpikeTenderSearchThatIsNotANumberMatchesTheAnnouncementOnly(t *testing.T) {
	t.Parallel()
	clauses, matches := seasonalYearEndSpikeClauses(indicator.RiskListFilter{TenderID: new("70-ОК")})
	require.True(t, matches)
	tender := clause(t, clauses, "trd_buy_number_annos").GetAnyOf()
	require.Len(t, tender, 1)
	assert.Equal(t, "70-ОК", tender[0].GetValues()[0].GetText())
}

func TestSeasonalYearEndSpikeSortFields(t *testing.T) {
	t.Parallel()
	defaults := []string{"december_share desc", "december_sum desc", "id asc"}
	cases := []struct {
		field     string
		ascending bool
		want      []string
	}{
		{"ID", true, []string{"id asc", "december_share desc", "december_sum desc"}},
		{"ID", false, []string{"id desc", "december_share desc", "december_sum desc"}},
		{"SPIKE_MONTH", false, defaults},
		{"SPIKE_MONTH_SUM", false, []string{"december_sum desc", "december_share desc", "id asc"}},
		{"AVERAGE_MONTH_SUM", true, append([]string{"average_month_sum asc"}, defaults...)},
		{"SPIKE_RATIO", true, []string{"december_share asc", "december_sum desc", "id asc"}},
		{"CONTRACT_COUNT", false, append([]string{"contract_count desc"}, defaults...)},
		{"YEAR", true, append([]string{"year asc"}, defaults...)},
		{"REGION", false, append([]string{"region_id desc"}, defaults...)},
		{"UNKNOWN", true, defaults},
	}
	for _, test := range cases {
		filter := indicator.RiskListFilter{SortField: &test.field, SortAsc: &test.ascending}
		orders := seasonalRiskOrder(filter, seasonalYearEndSpikeSortable,
			order("december_share", true), order("december_sum", true), order("id", false))
		assert.Equal(t, test.want, seasonalOrder(orders), "%s ascending=%t", test.field, test.ascending)
	}

	withoutDirection := indicator.RiskListFilter{SortField: new("YEAR")}
	assert.Equal(t, defaults, seasonalOrder(seasonalRiskOrder(withoutDirection, seasonalYearEndSpikeSortable,
		order("december_share", true), order("december_sum", true), order("id", false))), "a sort field without a direction is no sort")
}

func TestSeasonalYearEndSpikeListReadsAPageLargerThanAnalyticsAllows(t *testing.T) {
	t.Parallel()
	rows := make(tableRows, 0, 2500)
	for position := range 2500 {
		rows = append(rows, map[string]*analyticsv1.Cell{"evidence_key": textCell(fmt.Sprintf("%032x", position+1))})
	}
	fake := &tablesFake{tables: map[string]tableRows{seasonalYearEndSpikeTable: rows}}

	spikes, total, err := newTablesClient(t, fake).SeasonalYearEndSpikeReads().ListSeasonal(
		t.Context(), indicator.RiskListFilter{Offset: 100, Limit: 2200})
	require.NoError(t, err)
	assert.Equal(t, int64(2500), total)
	require.Len(t, spikes, 2200)

	require.Len(t, fake.queries, 4, "one count and three pages")
	var pages []*analyticsv1.QueryRequest
	for _, q := range fake.queries {
		if q.GetPage().GetLimit() > 0 {
			pages = append(pages, q)
		}
	}
	require.Len(t, pages, 3)
	assert.Equal(t, []uint64{100, 1100, 2100},
		[]uint64{pages[0].GetPage().GetOffset(), pages[1].GetPage().GetOffset(), pages[2].GetPage().GetOffset()})
	assert.Equal(t, []uint32{1000, 1000, 200},
		[]uint32{pages[0].GetPage().GetLimit(), pages[1].GetPage().GetLimit(), pages[2].GetPage().GetLimit()})
	require.Len(t, fake.exports, 1)
	assert.Len(t, fake.exports[0].GetWhere()[0].GetAnyOf()[0].GetValues(), 2200)
}

func TestSeasonalYearEndSpikeYearsTradeMethodsAndLastUpdated(t *testing.T) {
	t.Parallel()
	publishedAt := time.Date(2026, 9, 5, 3, 0, 0, 0, time.UTC)
	fake := &tablesFake{
		publishedAt: timestamppb.New(publishedAt),
		answer: func(request *analyticsv1.QueryRequest) tableRows {
			if request.GetColumns()[0] == "year" {
				return tableRows{{"year": integerCell(2025)}, {"year": integerCell(2024)}}
			}
			return tableRows{
				{"fakt_trade_name": textCell("")}, {"fakt_trade_name": textCell("  ")},
				{"fakt_trade_name": textCell("Аукцион")}, {"fakt_trade_name": textCell("Конкурс")},
			}
		},
	}
	reads := newTablesClient(t, fake).SeasonalYearEndSpikeReads()

	years, err := reads.ListYears(t.Context(), indicator.KeySeasonalYearEndSpike)
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2024}, years)
	methods, err := reads.ListTradeMethods(t.Context(), indicator.KeySeasonalYearEndSpike)
	require.NoError(t, err)
	assert.Equal(t, []string{"Аукцион", "Конкурс"}, methods, "blank names are left out")

	require.Len(t, fake.queries, 2)
	wantColumns := []string{"year", "fakt_trade_name"}
	wantDirections := []analyticsv1.SortDirection{
		analyticsv1.SortDirection_SORT_DIRECTION_DESC, analyticsv1.SortDirection_SORT_DIRECTION_ASC,
	}
	for position, request := range fake.queries {
		assert.Equal(t, "seasonal_year_end_spike", request.GetTable())
		assert.True(t, request.GetScope().GetAllRegions(), "which values exist does not depend on the user")
		assert.True(t, request.GetDistinct())
		assert.Equal(t, []string{wantColumns[position]}, request.GetColumns())
		require.Len(t, request.GetOrderBy(), 1)
		assert.Equal(t, wantColumns[position], request.GetOrderBy()[0].GetColumn())
		assert.Equal(t, wantDirections[position], request.GetOrderBy()[0].GetDirection())
	}

	updatedAt, err := reads.LastUpdated(t.Context(), indicator.KeySeasonalYearEndSpike)
	require.NoError(t, err)
	require.NotNil(t, updatedAt)
	assert.True(t, publishedAt.Equal(*updatedAt))

	unpublished := newTablesClient(t, &tablesFake{}).SeasonalYearEndSpikeReads()
	updatedAt, err = unpublished.LastUpdated(t.Context(), indicator.KeySeasonalYearEndSpike)
	require.NoError(t, err)
	assert.Nil(t, updatedAt)
}
