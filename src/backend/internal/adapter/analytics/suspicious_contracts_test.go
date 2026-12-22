package analytics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

var (
	suspiciousContractsPreventive = []int64{190, 290}
	suspiciousContractsFinal      = []int64{330}
	suspiciousContractsPublished  = time.Date(2026, 10, 13, 22, 35, 42, 0, time.UTC)
	suspiciousContractsChanged    = time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)
)

// suspiciousContractsFake is fakeAnalytics whose query answers also say when
// their build was published, as the analytics service does.
type suspiciousContractsFake struct {
	*fakeAnalytics
}

func (f suspiciousContractsFake) Query(
	ctx context.Context,
	request *connect.Request[analyticsv1.QueryRequest],
) (*connect.Response[analyticsv1.QueryResponse], error) {
	response, err := f.fakeAnalytics.Query(ctx, request)
	if err != nil {
		return nil, err
	}
	response.Msg.PublishedAt = timestamppb.New(suspiciousContractsPublished)
	return response, nil
}

func newSuspiciousContractsClient(t *testing.T, fake *fakeAnalytics) *Client {
	t.Helper()
	wrapped := suspiciousContractsFake{fakeAnalytics: fake}
	mux := http.NewServeMux()
	mux.Handle(analyticsv1connect.NewBuildServiceHandler(wrapped))
	mux.Handle(analyticsv1connect.NewReadServiceHandler(wrapped))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL, testToken)
	require.NoError(t, err)
	return client
}

func suspiciousContractsTextsCell(values ...string) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Texts{Texts: &analyticsv1.TextList{Values: values}}}
}

func suspiciousContractsIntegersCell(values ...int64) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Integers{Integers: &analyticsv1.IntegerList{Values: values}}}
}

func suspiciousContractsTimeCell(at time.Time) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(at)}}
}

// suspiciousContractsRow is a full row of the table with the given bidder
// total.
func suspiciousContractsRow(participantTotal int64) ([]string, *analyticsv1.Row) {
	columns := []string{
		"id", "contract_number", "trd_buy_id", "customer_bin", "customer_name", "customer_pid",
		"supplier_bin", "supplier_name", "supplier_pid", "contract_sum", "status_id",
		"last_update_date", "score", "risk_level", "top_reasons", "reason_details", "factor_breakdown", "algorithm_version",
		"participant_bins", "participant_names", "participant_pids", "participant_total",
	}
	cells := []*analyticsv1.Cell{
		integerCell(17), textCell("N-17"), integerCell(900), textCell("111"), textCell("Заказчик"), integerCell(5),
		textCell("222"), textCell("Поставщик"), integerCell(6), numberCell(1500.5), integerCell(190),
		suspiciousContractsTimeCell(suspiciousContractsChanged), integerCell(73), textCell("high"),
		suspiciousContractsTextsCell("Единственный участник закупки", "Повторные договоры"),
		textCell(`[{"code":"low_competition","numbers":{"participant_count":1}},` +
			`{"code":"shared_supplier_contacts","numbers":{"supplier_count":3},"contact_types":["phone"]}]`),
		textCell(`[{"factor":"low_competition","weight":0.3,"value":100,"contribution":30,"available":true},` +
			`{"factor":"price_deviation","weight":0,"value":0,"contribution":0,"available":false}]`), integerCell(3),
		suspiciousContractsTextsCell("333", "222"), suspiciousContractsTextsCell("Альфа", "Бета"),
		suspiciousContractsIntegersCell(8, 6), integerCell(participantTotal),
	}
	return columns, &analyticsv1.Row{Cells: cells}
}

func TestSuspiciousContractsListSendsEveryFilter(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	columns, row := suspiciousContractsRow(2)
	fake.columns, fake.rows = columns, []*analyticsv1.Row{row}
	reads := newSuspiciousContractsClient(t, fake).SuspiciousContractReads()

	contractID, regionID, minScore, maxScore := int64(17), 2, 10, 90
	from, to := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)
	items, total, freshness, err := reads.ListContracts(t.Context(), suspiciouscontracts.ListFilter{
		ContractID: &contractID, Page: 3, PageSize: 20,
		RegionID: &regionID, AllowedRegionIDs: []int64{1, 2, 3}, RegionIDs: []int32{2, 3},
		FromDate: &from, ToDate: &to, MinScore: &minScore, MaxScore: &maxScore,
		Years: []int32{2025}, Months: []int32{1, 12}, TradeMethods: []string{"Тендер"},
		CustomerName: " заказ ", CustomerBIN: "111", SupplierName: "пост", SupplierBIN: "222",
		RiskLevel: "HIGH", TenderID: " 90 ", FaktTradeMethod: "Аукцион",
		StatusIDs: []int64{190}, SortBy: "contractSum", SortOrder: "asc",
	}, suspiciousContractsPreventive, suspiciousContractsFinal)
	require.NoError(t, err)
	assert.Equal(t, int64(42), total)
	require.NotNil(t, freshness)
	assert.True(t, suspiciousContractsPublished.Equal(*freshness))
	require.Len(t, items, 1)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "suspicious_contracts", request.GetTable())
	// Allowed, requested, and the single region intersect.
	assert.Equal(t, []int32{2}, request.GetScope().GetAllowed().GetRegionIds())
	assert.True(t, request.GetWithTotal())
	assert.Equal(t, uint32(20), request.GetPage().GetLimit())
	assert.Equal(t, uint64(40), request.GetPage().GetOffset())
	assert.Equal(t, []*analyticsv1.Order{
		{Column: "contract_sum", Direction: analyticsv1.SortDirection_SORT_DIRECTION_ASC},
		{Column: "last_update_date", Direction: analyticsv1.SortDirection_SORT_DIRECTION_DESC},
	}, request.GetOrderBy())

	in := analyticsv1.Operator_OPERATOR_IN
	contains := analyticsv1.Operator_OPERATOR_CONTAINS
	where := request.GetWhere()
	statuses := clausesOn(where, "status_id")
	require.Len(t, statuses, 2)
	assert.Equal(t, condition("status_id", in, integerValues(suspiciousContractsPreventive)...), statuses[0].GetAnyOf()[0])
	assert.Equal(t, condition("status_id", in, integerValues([]int64{190})...), statuses[1].GetAnyOf()[0])
	assert.Equal(t, anyOf(condition("year", in, integerValues([]int32{2025})...)), clause(t, where, "year"))
	assert.Equal(t, anyOf(condition("contract_date", analyticsv1.Operator_OPERATOR_MONTH_IN, integerValues([]int32{1, 12})...)),
		clause(t, where, "contract_date"))

	methods := clausesOn(where, "fakt_trade_name")
	require.Len(t, methods, 2)
	assert.Equal(t, anyOf(condition("fakt_trade_name", in, textValues("Тендер")...)), methods[0])
	assert.Equal(t, anyOf(condition("fakt_trade_name", in, textValues("Аукцион")...)), methods[1])

	scores := clausesOn(where, "score")
	require.Len(t, scores, 2)
	assert.Equal(t, anyOf(condition("score", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, integerValues([]int{10})...)), scores[0])
	assert.Equal(t, anyOf(condition("score", analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, integerValues([]int{90})...)), scores[1])

	customers := clausesOn(where, "customer_bin")
	require.Len(t, customers, 2)
	assert.Equal(t, anyOf(
		condition("customer_bin", contains, textValues("заказ")...),
		condition("customer_name", contains, textValues("заказ")...),
	), customers[0])
	assert.Equal(t, anyOf(condition("customer_bin", in, textValues("111")...)), customers[1])
	suppliers := clausesOn(where, "supplier_bin")
	require.Len(t, suppliers, 2)
	assert.Equal(t, anyOf(
		condition("supplier_bin", contains, textValues("пост")...),
		condition("supplier_name", contains, textValues("пост")...),
	), suppliers[0])
	assert.Equal(t, anyOf(condition("supplier_bin", in, textValues("222")...)), suppliers[1])

	ids := clausesOn(where, "id")
	require.Len(t, ids, 2)
	assert.Equal(t, anyOf(
		condition("id", in, integerValues([]int64{17})...),
		condition("trd_buy_id", in, integerValues([]int64{17})...),
	), ids[0])
	assert.Equal(t, anyOf(condition("id", in, integerValues([]int64{17})...)), ids[1])
	assert.Equal(t, anyOf(
		condition("id_text", contains, textValues("90")...),
		condition("trd_buy_id_text", contains, textValues("90")...),
		condition("contract_number", contains, textValues("90")...),
	), clause(t, where, "id_text"))

	dates := clausesOn(where, "last_update_date")
	require.Len(t, dates, 2)
	assert.Equal(t, anyOf(condition("last_update_date", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, suspiciousContractsTimeValue(from))), dates[0])
	assert.Equal(t, anyOf(condition("last_update_date", analyticsv1.Operator_OPERATOR_LESS, suspiciousContractsTimeValue(to))), dates[1])
	assert.Equal(t, anyOf(condition("risk_level", in, textValues("high")...)), clause(t, where, "risk_level"))
	assert.Len(t, where, 18)
}

func TestSuspiciousContractsListMapsRows(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	columns, row := suspiciousContractsRow(500)
	columns = append(columns, "missing")
	fake.columns = columns
	// The second row has only an identifier: every other value is missing.
	sparse := &analyticsv1.Row{Cells: []*analyticsv1.Cell{integerCell(18)}}
	fake.rows = []*analyticsv1.Row{row, sparse}
	reads := newSuspiciousContractsClient(t, fake).SuspiciousContractReads()

	items, _, _, err := reads.ListContracts(t.Context(), suspiciouscontracts.ListFilter{}, nil, nil)
	require.NoError(t, err)
	require.Len(t, items, 2)

	assert.Equal(t, suspiciouscontracts.Contract{
		ContractID: 17, ContractNumber: "N-17", TrdBuyID: 900,
		CustomerBIN: "111", CustomerName: "Заказчик", CustomerPID: 5,
		SupplierBIN: "222", SupplierName: "Поставщик", SupplierPID: 6,
		Participants: []suspiciouscontracts.Participant{
			{SupplierBIN: "333", SupplierName: "Альфа", SupplierPID: 8},
			{SupplierBIN: "222", SupplierName: "Бета", SupplierPID: 6},
		},
		ContractSum: 1500.5, StatusID: 190, LastUpdateDate: suspiciousContractsChanged,
		Score: 73, RiskLevel: "high",
		TopReasons: []string{"Единственный участник закупки", "Повторные договоры"},
		Reasons: []suspiciouscontracts.Reason{
			{Code: "low_competition", Numbers: map[string]float64{"participant_count": 1}},
			{Code: "shared_supplier_contacts", Numbers: map[string]float64{"supplier_count": 3}, ContactTypes: []string{"phone"}},
		},
		FactorBreakdown: []suspiciouscontracts.FactorBreakdown{
			{Factor: "low_competition", Weight: 0.3, Value: 100, Contribution: 30, Available: true},
			{Factor: "price_deviation"},
		},
		AlgorithmVersion: 3,
	}, items[0])

	assert.Equal(t, suspiciouscontracts.Contract{
		ContractID:      18,
		Participants:    []suspiciouscontracts.Participant{},
		TopReasons:      []string{},
		Reasons:         []suspiciouscontracts.Reason{},
		FactorBreakdown: []suspiciouscontracts.FactorBreakdown{},
	}, items[1])
}

func TestSuspiciousContractsListRefusesTruncatedBidders(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	columns, row := suspiciousContractsRow(501)
	fake.columns, fake.rows = columns, []*analyticsv1.Row{row}
	reads := newSuspiciousContractsClient(t, fake).SuspiciousContractReads()

	_, _, _, err := reads.ListContracts(t.Context(), suspiciouscontracts.ListFilter{}, nil, nil)
	require.ErrorIs(t, err, ErrSuspiciousContractHydrationLimitExceeded)
	assert.Contains(t, err.Error(), "contract 17")
}

func TestSuspiciousContractsListRejectsMalformedBreakdown(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{
		columns: []string{"id", "factor_breakdown"},
		rows:    []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(17), textCell("[{")}}},
	}
	reads := newSuspiciousContractsClient(t, fake).SuspiciousContractReads()

	_, _, _, err := reads.ListContracts(t.Context(), suspiciouscontracts.ListFilter{}, nil, nil)
	require.ErrorContains(t, err, "breakdown of suspicious contract 17")
}

func TestSuspiciousContractsListDefaults(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		filter     suspiciouscontracts.ListFilter
		preventive []int64
		final      []int64
		limit      uint32
		offset     uint64
		order      []*analyticsv1.Order
		where      []*analyticsv1.Clause
	}{
		{
			name:       "first page by score",
			preventive: suspiciousContractsPreventive, final: suspiciousContractsFinal,
			limit: 50,
			order: []*analyticsv1.Order{order("score", true), order("last_update_date", true)},
			where: []*analyticsv1.Clause{anyOf(condition("status_id", analyticsv1.Operator_OPERATOR_IN, integerValues(suspiciousContractsPreventive)...))},
		},
		{
			name:   "page size capped, ascending score",
			filter: suspiciouscontracts.ListFilter{Page: 3, PageSize: 500, SortBy: "score", SortOrder: "ASC"},
			final:  suspiciousContractsFinal,
			limit:  100, offset: 200,
			order: []*analyticsv1.Order{order("score", false), order("last_update_date", true)},
			where: []*analyticsv1.Clause{anyOf(condition("status_id", analyticsv1.Operator_OPERATOR_NOT_IN, integerValues(suspiciousContractsFinal)...))},
		},
		{
			name:   "by last change",
			filter: suspiciouscontracts.ListFilter{SortBy: "lastUpdateDate", SortOrder: "asc"},
			limit:  50,
			order:  []*analyticsv1.Order{order("last_update_date", false)},
		},
		{
			name:   "blank searches are not filters",
			filter: suspiciouscontracts.ListFilter{CustomerName: " ", SupplierName: " ", TenderID: " ", SortBy: "contractSum"},
			limit:  50,
			order:  []*analyticsv1.Order{order("contract_sum", true), order("last_update_date", true)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeAnalytics{}
			reads := newSuspiciousContractsClient(t, fake).SuspiciousContractReads()

			items, _, _, err := reads.ListContracts(t.Context(), test.filter, test.preventive, test.final)
			require.NoError(t, err)
			assert.Empty(t, items)
			require.Len(t, fake.queries, 1)
			request := fake.queries[0]
			assert.True(t, request.GetScope().GetAllRegions())
			assert.Equal(t, test.limit, request.GetPage().GetLimit())
			assert.Equal(t, test.offset, request.GetPage().GetOffset())
			assert.Equal(t, test.order, request.GetOrderBy())
			assert.Equal(t, test.where, request.GetWhere())
		})
	}
}

func TestSuspiciousContractsListWithoutCommonRegionReadsNothing(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{publishedAt: timestamppb.New(suspiciousContractsPublished)}
	reads := newSuspiciousContractsClient(t, fake).SuspiciousContractReads()

	items, total, freshness, err := reads.ListContracts(t.Context(), suspiciouscontracts.ListFilter{
		AllowedRegionIDs: []int64{1}, RegionIDs: []int32{2},
	}, suspiciousContractsPreventive, nil)
	require.NoError(t, err)
	assert.Empty(t, fake.queries)
	assert.Empty(t, items)
	assert.Zero(t, total)
	require.NotNil(t, freshness)
	assert.True(t, suspiciousContractsPublished.Equal(*freshness))
}

func TestSuspiciousContractsExportBatchFromStart(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{"suspicious_contracts": {
		{
			"id": integerCell(17), "contract_number": textCell("N-17"), "customer_bin": textCell("111"),
			"supplier_bin": textCell("222"), "contract_sum": numberCell(10), "status_id": integerCell(190),
			"score": integerCell(73), "risk_level": textCell("high"),
			"top_reasons":      suspiciousContractsTextsCell("a", "b"),
			"last_update_date": suspiciousContractsTimeCell(suspiciousContractsChanged),
		},
		{"id": integerCell(18)},
	}}}
	reads := newTablesClient(t, fake).SuspiciousContractReads()

	contractID, minScore := int64(5), 40
	items, err := reads.ListExportBatch(t.Context(), suspiciouscontracts.ListFilter{
		Years: []int32{2025}, RegionIDs: []int32{1, 2}, MinScore: &minScore,
		CustomerBIN: "111", SupplierName: "пост", SupplierBIN: "222", ContractID: &contractID,
		// Not applied by the export.
		RiskLevel: "high", StatusIDs: []int64{190},
	}, []int64{2, 3}, 0, 1500, suspiciousContractsPreventive, nil)
	require.NoError(t, err)

	require.Len(t, items, 2)
	assert.Equal(t, suspiciouscontracts.Contract{
		ContractID: 17, ContractNumber: "N-17", CustomerBIN: "111", SupplierBIN: "222",
		ContractSum: 10, StatusID: 190, Score: 73, RiskLevel: "high",
		TopReasons: []string{"a", "b"}, LastUpdateDate: suspiciousContractsChanged,
	}, items[0])
	assert.Equal(t, suspiciouscontracts.Contract{ContractID: 18, TopReasons: []string{}}, items[1])

	// A batch above one analytics service page is asked for one page at a time.
	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, uint32(1000), request.GetPage().GetLimit())
	assert.Equal(t, []int32{2}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, suspiciousContractsExportColumns, request.GetColumns())
	assert.Equal(t, []*analyticsv1.Order{order("score", true), order("last_update_date", true)}, request.GetOrderBy())
	contains, in := analyticsv1.Operator_OPERATOR_CONTAINS, analyticsv1.Operator_OPERATOR_IN
	assert.Equal(t, []*analyticsv1.Clause{
		anyOf(condition("status_id", in, integerValues(suspiciousContractsPreventive)...)),
		anyOf(condition("year", in, integerValues([]int32{2025})...)),
		anyOf(condition("score", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, integerValues([]int{40})...)),
		anyOf(condition("customer_bin", contains, textValues("111")...), condition("customer_name", contains, textValues("111")...)),
		anyOf(condition("supplier_bin", contains, textValues("пост")...), condition("supplier_name", contains, textValues("пост")...)),
		anyOf(condition("id", in, integerValues([]int64{5})...), condition("trd_buy_id", in, integerValues([]int64{5})...)),
	}, request.GetWhere())
}

func TestSuspiciousContractsExportBatchContinuesAfterCursor(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{answer: func(request *analyticsv1.QueryRequest) tableRows {
		if request.GetPage().GetLimit() == 1 {
			return tableRows{{"score": integerCell(73), "last_update_date": suspiciousContractsTimeCell(suspiciousContractsChanged)}}
		}
		return tableRows{{"id": integerCell(19)}}
	}}
	reads := newTablesClient(t, fake).SuspiciousContractReads()

	items, err := reads.ListExportBatch(t.Context(), suspiciouscontracts.ListFilter{}, nil, 17, 100, nil, suspiciousContractsFinal)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, int64(19), items[0].ContractID)

	require.Len(t, fake.queries, 2)
	cursor := fake.queries[0]
	assert.True(t, cursor.GetScope().GetAllRegions())
	assert.Equal(t, []string{"score", "last_update_date"}, cursor.GetColumns())
	assert.Equal(t, []*analyticsv1.Clause{anyOf(condition("id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{17})...))}, cursor.GetWhere())

	score := integerValues([]int64{73})
	changed := suspiciousContractsTimeValue(suspiciousContractsChanged)
	assert.Equal(t, []*analyticsv1.Clause{
		anyOf(condition("status_id", analyticsv1.Operator_OPERATOR_NOT_IN, integerValues(suspiciousContractsFinal)...)),
		anyOf(condition("score", analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, score...)),
		anyOf(
			condition("score", analyticsv1.Operator_OPERATOR_LESS, score...),
			condition("last_update_date", analyticsv1.Operator_OPERATOR_LESS_OR_EQUAL, changed),
		),
		anyOf(
			condition("score", analyticsv1.Operator_OPERATOR_LESS, score...),
			condition("last_update_date", analyticsv1.Operator_OPERATOR_LESS, changed),
			condition("id", analyticsv1.Operator_OPERATOR_GREATER, integerValues([]int64{17})...),
		),
	}, fake.queries[1].GetWhere())
	assert.Equal(t, uint32(100), fake.queries[1].GetPage().GetLimit())
}

func TestSuspiciousContractsExportBatchAfterMissingCursorIsEmpty(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{}
	reads := newTablesClient(t, fake).SuspiciousContractReads()

	items, err := reads.ListExportBatch(t.Context(), suspiciouscontracts.ListFilter{}, nil, 17, 100, nil, nil)
	require.NoError(t, err)
	assert.Empty(t, items)
	assert.Len(t, fake.queries, 1)
}

func TestSuspiciousContractsFilterOptions(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{answer: func(request *analyticsv1.QueryRequest) tableRows {
		if request.GetColumns()[0] == "year" {
			return tableRows{{"year": integerCell(2026)}, {"year": integerCell(2025)}, {}}
		}
		return tableRows{{"fakt_trade_name": textCell("")}, {"fakt_trade_name": textCell("Аукцион")}, {"fakt_trade_name": textCell("Тендер")}}
	}}
	reads := newTablesClient(t, fake).SuspiciousContractReads()

	years, methods, err := reads.ListFilterOptions(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int32{2026, 2025}, years)
	assert.Equal(t, []string{"Аукцион", "Тендер"}, methods)

	require.Len(t, fake.queries, 2)
	ordersByColumn := make(map[string][]*analyticsv1.Order, len(fake.queries))
	for _, request := range fake.queries {
		assert.Equal(t, "suspicious_contracts", request.GetTable())
		assert.True(t, request.GetDistinct())
		assert.True(t, request.GetScope().GetAllRegions())
		if cols := request.GetColumns(); len(cols) > 0 {
			ordersByColumn[cols[0]] = request.GetOrderBy()
		}
	}
	assert.Equal(t, []*analyticsv1.Order{order("year", true)}, ordersByColumn["year"])
	assert.Equal(t, []*analyticsv1.Order{order("fakt_trade_name", false)}, ordersByColumn["fakt_trade_name"])
}

func TestSuspiciousContractsBackfillOnlyBeforeFirstBuild(t *testing.T) {
	t.Parallel()

	fake := &fakeAnalytics{}
	reads := newSuspiciousContractsClient(t, fake).SuspiciousContractReads()
	pending, err := reads.ScoringBackfillInProgress(t.Context())
	require.NoError(t, err)
	assert.True(t, pending)

	fake.publishedAt = timestamppb.New(suspiciousContractsPublished)
	pending, err = reads.ScoringBackfillInProgress(t.Context())
	require.NoError(t, err)
	assert.False(t, pending)
}

// TestSuspiciousContractReadsAgainstLiveAnalytics sends every read to a running
// The analytics service whose published build has the suspicious_contracts table, once plain
// and once with every filter, so the real reader checks every column and
// operator. It is read-only and runs when ANALYTICS_LIVE_READS_URL and
// ANALYTICS_LIVE_TOKEN are set.
func TestSuspiciousContractReadsAgainstLiveAnalytics(t *testing.T) {
	baseURL, token := os.Getenv("ANALYTICS_LIVE_READS_URL"), os.Getenv("ANALYTICS_LIVE_TOKEN")
	if baseURL == "" || token == "" {
		t.Skip("set ANALYTICS_LIVE_READS_URL and ANALYTICS_LIVE_TOKEN to read from a running analytics service")
	}
	client, err := NewClient(baseURL, token)
	require.NoError(t, err)
	reads := client.SuspiciousContractReads()
	ctx := t.Context()

	items, total, freshness, err := reads.ListContracts(ctx, suspiciouscontracts.ListFilter{PageSize: 5},
		suspiciousContractsPreventive, suspiciousContractsFinal)
	require.NoError(t, err)
	assert.NotEmpty(t, items)
	assert.Positive(t, total)
	assert.NotNil(t, freshness)

	// Filters are chosen to be valid, not to match.
	contractID, regionID, minScore, maxScore := int64(1), 1, 0, 100
	from, to := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	full := suspiciouscontracts.ListFilter{
		ContractID: &contractID, Page: 2, PageSize: 5, RegionID: &regionID,
		AllowedRegionIDs: []int64{1, 2}, RegionIDs: []int32{1}, FromDate: &from, ToDate: &to,
		MinScore: &minScore, MaxScore: &maxScore, Years: []int32{2025}, Months: []int32{1, 12},
		TradeMethods: []string{"Тендер"}, CustomerName: "а", CustomerBIN: "1", SupplierName: "о",
		SupplierBIN: "2", RiskLevel: "high", TenderID: "3", FaktTradeMethod: "Тендер",
		StatusIDs: []int64{190}, SortBy: "lastUpdateDate", SortOrder: "asc",
	}
	_, _, _, err = reads.ListContracts(ctx, full, suspiciousContractsPreventive, suspiciousContractsFinal)
	require.NoError(t, err)
	_, _, _, err = reads.ListContracts(ctx, suspiciouscontracts.ListFilter{SortBy: "contractSum"}, nil, suspiciousContractsFinal)
	require.NoError(t, err)

	batch, err := reads.ListExportBatch(ctx, suspiciouscontracts.ListFilter{}, nil, 0, 3, suspiciousContractsPreventive, nil)
	require.NoError(t, err)
	require.Len(t, batch, 3)
	next, err := reads.ListExportBatch(ctx, suspiciouscontracts.ListFilter{}, nil, batch[1].ContractID, 1, suspiciousContractsPreventive, nil)
	require.NoError(t, err)
	require.Len(t, next, 1)
	assert.Equal(t, batch[2].ContractID, next[0].ContractID)
	_, err = reads.ListExportBatch(ctx, full, []int64{1, 2}, batch[0].ContractID, 1500, suspiciousContractsPreventive, nil)
	require.NoError(t, err)

	years, methods, err := reads.ListFilterOptions(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, years)
	assert.NotEmpty(t, methods)
	pending, err := reads.ScoringBackfillInProgress(ctx)
	require.NoError(t, err)
	assert.False(t, pending)
}
