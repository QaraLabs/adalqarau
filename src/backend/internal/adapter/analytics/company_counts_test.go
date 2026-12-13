package analytics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

// tableFake answers reads with a response per call, in order, and records
// the requests.
type tableFake struct {
	analyticsv1connect.UnimplementedReadServiceHandler
	analyticsv1connect.UnimplementedBuildServiceHandler

	mu         sync.Mutex
	responses  []*analyticsv1.QueryResponse
	byKey      map[string]*analyticsv1.QueryResponse
	queries    []*analyticsv1.QueryRequest
	aggregates []*analyticsv1.AggregateRequest
	// publishes are the builds successive callers find published; the last
	// one stays. Empty means a build named "published".
	publishes []string
	pins      int
	// failure answers every query when set.
	failure error
}

func (f *tableFake) GetPublishedBuild(
	context.Context,
	*connect.Request[analyticsv1.GetPublishedBuildRequest],
) (*connect.Response[analyticsv1.GetPublishedBuildResponse], error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pins++
	id := "published"
	if len(f.publishes) > 0 {
		id = f.publishes[0]
		if len(f.publishes) > 1 {
			f.publishes = f.publishes[1:]
		}
	}
	if id == "" {
		return connect.NewResponse(&analyticsv1.GetPublishedBuildResponse{}), nil
	}
	return connect.NewResponse(&analyticsv1.GetPublishedBuildResponse{Build: &analyticsv1.Build{
		BuildId: id, PublishedAt: timestamppb.Now(),
	}}), nil
}

func (f *tableFake) next() *analyticsv1.QueryResponse {
	if len(f.responses) == 0 {
		return &analyticsv1.QueryResponse{}
	}
	response := f.responses[0]
	f.responses = f.responses[1:]
	return response
}

func (f *tableFake) Query(_ context.Context, request *connect.Request[analyticsv1.QueryRequest]) (*connect.Response[analyticsv1.QueryResponse], error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queries = append(f.queries, request.Msg)
	if f.failure != nil {
		return nil, f.failure
	}
	if resp, ok := f.byKey[request.Msg.GetTable()]; ok {
		return connect.NewResponse(resp), nil
	}
	return connect.NewResponse(f.next()), nil
}

func (f *tableFake) Aggregate(_ context.Context, request *connect.Request[analyticsv1.AggregateRequest]) (*connect.Response[analyticsv1.AggregateResponse], error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.aggregates = append(f.aggregates, request.Msg)
	key := request.Msg.GetTable() + ":" + strings.Join(request.Msg.GetGroupBy(), ",")
	if resp, ok := f.byKey[key]; ok {
		return connect.NewResponse(&analyticsv1.AggregateResponse{Columns: resp.GetColumns(), Rows: resp.GetRows(), Total: resp.GetTotal()}), nil
	}
	next := f.next()
	return connect.NewResponse(&analyticsv1.AggregateResponse{Columns: next.GetColumns(), Rows: next.GetRows(), Total: next.GetTotal()}), nil
}

func newTableClient(t *testing.T, fake *tableFake) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(analyticsv1connect.NewReadServiceHandler(fake))
	mux.Handle(analyticsv1connect.NewBuildServiceHandler(fake))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	client, err := NewClient(server.URL, testToken)
	require.NoError(t, err)
	return client
}

func withRegions(regions ...region.Region) context.Context {
	return authctx.SetContextInfo(context.Background(), authctx.ContextInfo{UserID: 1, Regions: regions})
}

func row(cells ...*analyticsv1.Cell) *analyticsv1.Row { return &analyticsv1.Row{Cells: cells} }

func measureNames(measures []*analyticsv1.Measure) []string {
	names := make([]string, 0, len(measures))
	for _, measure := range measures {
		names = append(names, measure.GetName())
	}
	return names
}

func TestSearchCompaniesOfARestrictedCallerAddsUpItsRegions(t *testing.T) {
	t.Parallel()
	fake := &tableFake{responses: []*analyticsv1.QueryResponse{
		{
			Columns: []string{"bin", "pid", "name_order", "total", "risk_sum", "risk_max", "scored_contracts", "risk"},
			Rows: []*analyticsv1.Row{
				row(textCell("111"), integerCell(0), integerCell(3), integerCell(5), integerCell(0), integerCell(0), integerCell(0), integerCell(0)),
				row(textCell("222"), integerCell(9), integerCell(1), integerCell(2), integerCell(70), integerCell(70), integerCell(1), integerCell(70)),
			},
			Total: 12,
		},
		{
			Columns: []string{"bin", "pid", "name_ru", "full_name_ru", "name_kk", "full_name_kk", "count_super_dumping"},
			Rows: []*analyticsv1.Row{
				row(textCell("222"), integerCell(9), textCell("Б"), textCell(""), textCell(""), textCell(""), integerCell(2)),
				// Companies without a portal participant share pid 0, so
				// the details may hold cards of the same pid off the page.
				row(textCell("333"), integerCell(0), textCell("В"), textCell(""), textCell(""), textCell(""), integerCell(9)),
				row(textCell("111"), integerCell(0), textCell("А"), textCell(""), textCell(""), textCell(""), integerCell(5)),
			},
		},
	}}
	reads := newTableClient(t, fake).CompanyCountReads()

	result, err := reads.SearchCompanies(withRegions(1, 2), "строй сервис",
		[]companyindicators.IndicatorType{companyindicators.IndicatorContractSumIncrease},
		companyindicators.CompanySearchSortTotalIndicators, 0, 20, 40)
	require.NoError(t, err)

	require.Len(t, fake.aggregates, 2)
	rank := fake.aggregates[0]
	assert.Equal(t, "company_search_regions", rank.GetTable())
	assert.Equal(t, []int32{1, 2}, rank.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, []string{"bin", "pid", "name_order"}, rank.GetGroupBy())
	assert.Equal(t, []string{"total", "risk_sum", "risk_max", "scored_contracts"}, measureNames(rank.GetMeasures()))
	assert.NotContains(t, rank.GetMeasures()[0].GetColumns(), "contract_sum_increase")
	assert.Len(t, rank.GetMeasures()[0].GetColumns(), len(searchIndicators)-1)
	assert.Equal(t, "risk", rank.GetFormulas()[0].GetName())
	assert.Equal(t, int64(1), rank.GetHaving()[0].GetAnyOf()[0].GetValues()[0].GetInteger(), "at least one signal")
	assert.Equal(t, []*analyticsv1.Order{order("total", true), order("risk", true), order("name_order", false)}, rank.GetOrderBy())
	assert.Equal(t, uint64(40), rank.GetPage().GetOffset())
	assert.True(t, rank.GetWithTotal())
	// One clause per word: the word in a Russian name or the query in a Kazakh one.
	require.Len(t, rank.GetWhere(), 2)
	assert.Len(t, rank.GetWhere()[0].GetAnyOf(), 4)

	details := fake.aggregates[1]
	require.Len(t, details.GetWhere(), 2)
	assert.Equal(t, []string{"111", "222"}, []string{
		details.GetWhere()[0].GetAnyOf()[0].GetValues()[0].GetText(),
		details.GetWhere()[0].GetAnyOf()[0].GetValues()[1].GetText(),
	})
	assert.Equal(t, []int64{0, 9}, []int64{
		details.GetWhere()[1].GetAnyOf()[0].GetValues()[0].GetInteger(),
		details.GetWhere()[1].GetAnyOf()[0].GetValues()[1].GetInteger(),
	})

	assert.Equal(t, int32(12), result.TotalCount)
	require.Len(t, result.Companies, 2)
	// In the order of the ranking, not of the details.
	assert.Equal(t, "111", result.Companies[0].BIN)
	assert.Equal(t, int32(5), result.Companies[0].TotalCount)
	assert.Equal(t, int32(5), result.Companies[0].SuperDumping)
	assert.Empty(t, result.Companies[0].RiskLevel, "no scored contracts, no risk level")
	assert.Equal(t, "222", result.Companies[1].BIN)
	assert.Equal(t, companyindicators.RiskLevelHigh, result.Companies[1].RiskLevel)
}

func TestSearchCompaniesNationallyReadsOneRowPerCard(t *testing.T) {
	t.Parallel()
	fake := &tableFake{}
	reads := newTableClient(t, fake).CompanyCountReads()

	_, err := reads.SearchCompanies(withRegions(), "", nil, companyindicators.CompanySearchSortRiskScore, 3, 20, 0)
	require.NoError(t, err)
	_, err = reads.SearchCompanies(withRegions(), "123456789012", nil, companyindicators.CompanySearchSortRiskScore, 0, 20, 0)
	require.NoError(t, err)

	require.Len(t, fake.aggregates, 2, "no page, no details")
	top := fake.aggregates[0]
	assert.Equal(t, "company_search", top.GetTable())
	assert.True(t, top.GetScope().GetAllRegions())
	assert.Equal(t, []string{"bin", "pid", "name_order"}, top.GetGroupBy())
	assert.Equal(t, []string{"total", "risk", "scored_contracts"}, measureNames(top.GetMeasures()))
	assert.Empty(t, top.GetFormulas())
	assert.Equal(t, int64(3), top.GetHaving()[0].GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Equal(t, []*analyticsv1.Order{order("risk", true), order("total", true), order("name_order", false)}, top.GetOrderBy())

	exact := fake.aggregates[1]
	assert.Empty(t, exact.GetOrderBy(), "an exact BIN matches one company; no sort is needed")
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, exact.GetWhere()[0].GetAnyOf()[0].GetOp())
}

func TestSearchCompaniesWithoutAnythingToCountReadsNothing(t *testing.T) {
	t.Parallel()
	fake := &tableFake{}
	reads := newTableClient(t, fake).CompanyCountReads()
	var all []companyindicators.IndicatorType
	for _, column := range searchIndicators {
		all = append(all, column.indicator)
	}

	nothing, err := reads.SearchCompanies(withRegions(), "", all, companyindicators.CompanySearchSortTotalIndicators, 0, 20, 0)
	require.NoError(t, err)
	unscoped, err := reads.SearchCompanies(context.Background(), "", nil, companyindicators.CompanySearchSortTotalIndicators, 0, 20, 0)
	require.NoError(t, err)

	assert.Empty(t, fake.aggregates)
	assert.Empty(t, nothing.Companies)
	assert.Empty(t, unscoped.Companies)
}

func TestCompanySearchConditionsFollowPostgresMatching(t *testing.T) {
	t.Parallel()
	tests := []struct {
		query   string
		clauses int
		op      analyticsv1.Operator
	}{
		{"", 0, 0},
		{"0405", 1, analyticsv1.Operator_OPERATOR_STARTS_WITH},
		{"123456789012", 1, analyticsv1.Operator_OPERATOR_IN},
		// Matched literally in every name.
		{"50%", 1, analyticsv1.Operator_OPERATOR_CONTAINS},
		// No word: only the Kazakh names can match.
		{"--", 1, analyticsv1.Operator_OPERATOR_CONTAINS},
		{"ТОО «Ромашка»", 2, analyticsv1.Operator_OPERATOR_CONTAINS},
	}
	for _, test := range tests {
		clauses := companySearchConditions(test.query)
		require.Len(t, clauses, test.clauses, test.query)
		if test.clauses > 0 {
			assert.Equal(t, test.op, clauses[0].GetAnyOf()[0].GetOp(), test.query)
		}
	}
	assert.Len(t, companySearchConditions("50%")[0].GetAnyOf(), 4)
	assert.Len(t, companySearchConditions("--")[0].GetAnyOf(), 2)
}

func TestCompanySummaryOfARestrictedCallerCountsDistinctSignals(t *testing.T) {
	t.Parallel()
	fake := &tableFake{byKey: map[string]*analyticsv1.QueryResponse{
		"company_indicator_signals:indicator": {Columns: []string{"indicator", "signals"}, Rows: []*analyticsv1.Row{
			row(textCell("joint_bidders_pairs"), integerCell(2)),
			row(textCell("joint_bidders_triples"), integerCell(1)),
			row(textCell("super_dumping"), integerCell(4)),
		}},
		"company_indicator_signals:indicator,year": {Columns: []string{"indicator", "year", "signals"}, Rows: []*analyticsv1.Row{
			row(textCell("super_dumping"), integerCell(2024), integerCell(1)),
			row(textCell("super_dumping"), integerCell(2025), integerCell(3)),
			row(textCell("joint_bidders_pairs"), integerCell(2025), integerCell(2)),
			row(textCell("joint_bidders_triples"), integerCell(2025), integerCell(1)),
		}},
	}}
	reads := newTableClient(t, fake).CompanyCountReads()

	summary, err := reads.GetCompanyIndicatorsSummary(withRegions(5), "111", 2025)
	require.NoError(t, err)

	require.Len(t, fake.aggregates, 2)
	var groups [][]string
	for _, agg := range fake.aggregates {
		assert.Equal(t, "company_indicator_signals", agg.GetTable())
		assert.Equal(t, analyticsv1.AggregateFunction_AGGREGATE_FUNCTION_COUNT_DISTINCT, agg.GetMeasures()[0].GetFunction())
		groups = append(groups, agg.GetGroupBy())
	}
	assert.ElementsMatch(t, [][]string{{"indicator"}, {"indicator", "year"}}, groups)
	assert.Equal(t, int32(6), summary.SelectedYearCount)
	assert.Equal(t, int32(3), summary.FrequentCobiddersCount)
	assert.Equal(t, int32(3), summary.DumpingContractsCount)
}

func TestCompanySummaryNationallyReadsTheStoredCounts(t *testing.T) {
	t.Parallel()
	fake := &tableFake{byKey: map[string]*analyticsv1.QueryResponse{
		"company_indicator_counts": {Columns: []string{"bin", "super_dumping", "total_count"}, Rows: []*analyticsv1.Row{row(textCell("111"), integerCell(4), integerCell(4))}},
		"company_indicator_yearly_counts": {Columns: []string{"bin", "year", "super_dumping", "total_count"}, Rows: []*analyticsv1.Row{
			row(textCell("111"), integerCell(2025), integerCell(3), integerCell(3)),
			row(textCell("111"), integerCell(2024), integerCell(1), integerCell(1)),
		}},
	}}
	reads := newTableClient(t, fake).CompanyCountReads()

	summary, err := reads.GetCompanyIndicatorsSummary(withRegions(), "111", 0)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"company_indicator_counts", "company_indicator_yearly_counts"},
		[]string{fake.queries[0].GetTable(), fake.queries[1].GetTable()})
	assert.Equal(t, int32(4), summary.TotalCount)
	assert.Equal(t, int32(4), summary.DumpingContractsCount)
}

func TestCompanyRiskOfARestrictedCallerCombinesItsRegions(t *testing.T) {
	t.Parallel()
	may := time.Date(2026, 5, 1, 0, 0, 0, 0, calendarZone)
	june := time.Date(2026, 6, 1, 0, 0, 0, 0, calendarZone)
	parts := []string{"region_id", "score_sum", "score_max", "contracts_count", "high_count", "medium_count", "low_count"}
	fake := &tableFake{byKey: map[string]*analyticsv1.QueryResponse{
		"company_regional_risk": {Columns: parts, Rows: []*analyticsv1.Row{
			// 5 / 2 * 0.6 + 0 = 1.5, which rounds up.
			row(integerCell(1), integerCell(5), integerCell(0), integerCell(2), integerCell(0), integerCell(0), integerCell(2)),
		}},
		"company_regional_risk_trend": {Columns: []string{"period", "score_sum", "score_max", "contracts_count"}, Rows: []*analyticsv1.Row{
			row(&analyticsv1.Cell{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(june)}}, integerCell(80), integerCell(80), integerCell(1)),
			row(&analyticsv1.Cell{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(may)}}, integerCell(10), integerCell(10), integerCell(1)),
			row(&analyticsv1.Cell{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(june)}}, integerCell(20), integerCell(20), integerCell(1)),
		}},
	}}
	reads := newTableClient(t, fake).CompanyRiskReads()
	reads.now = func() time.Time { return time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC) }

	summary, err := reads.GetCompanyRiskSummary(withRegions(1, 2), "111", 0)
	require.NoError(t, err)

	byTable := make(map[string]*analyticsv1.QueryRequest, len(fake.queries))
	for _, q := range fake.queries {
		byTable[q.GetTable()] = q
	}
	require.Contains(t, byTable, "company_regional_risk")
	require.Contains(t, byTable, "company_regional_risk_trend")
	start := byTable["company_regional_risk_trend"].GetWhere()[2].GetAnyOf()[0].GetValues()[0].GetTime().AsTime()
	assert.Equal(t, may, start.In(calendarZone), "the current month and the five before it")
	assert.Equal(t, int32(2), summary.RiskScore)
	assert.Equal(t, int32(2), summary.SuspiciousContracts)
	assert.Equal(t, companyindicators.RiskLevelLow, summary.RiskLevel)
	assert.Equal(t, []companyindicators.RiskTrendPoint{
		{Period: "2026-05", RiskScore: 10, RiskLevel: companyindicators.RiskLevelLow, ContractsCount: 1},
		// (12 * 100 + 8 * 80 * 2 + 10 * 2) div 40 = 62: 50 * 0.6 + 80 * 0.4.
		{Period: "2026-06", RiskScore: 62, RiskLevel: companyindicators.RiskLevelMedium, ContractsCount: 2},
	}, summary.Trend)
}

func TestCompanyRiskNationallyReadsTheStoredRisk(t *testing.T) {
	t.Parallel()
	fake := &tableFake{byKey: map[string]*analyticsv1.QueryResponse{
		"company_risk": {Columns: []string{"risk_score", "suspicious_contracts_count", "high_risk_contracts_count"},
			Rows: []*analyticsv1.Row{row(integerCell(70), integerCell(3), integerCell(2))}},
		"company_risk_trend": {},
	}}
	reads := newTableClient(t, fake).CompanyRiskReads()

	summary, err := reads.GetCompanyRiskSummary(withRegions(), "111", 2025)
	require.NoError(t, err)
	byTable := make(map[string]*analyticsv1.QueryRequest, len(fake.queries))
	for _, q := range fake.queries {
		byTable[q.GetTable()] = q
	}
	assert.ElementsMatch(t, []string{"company_risk", "company_risk_trend"}, []string{fake.queries[0].GetTable(), fake.queries[1].GetTable()})
	assert.Equal(t, int64(2025), byTable["company_risk"].GetWhere()[1].GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Equal(t, companyindicators.RiskSummary{RiskScore: 70, RiskLevel: companyindicators.RiskLevelHigh,
		SuspiciousContracts: 3, HighRiskContracts: 2}, *summary)

	empty, err := reads.GetCompanyRiskSummary(context.Background(), "111", 0)
	require.NoError(t, err)
	assert.Equal(t, companyindicators.RiskSummary{}, *empty)
}
