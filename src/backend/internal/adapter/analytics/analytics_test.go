package analytics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

const testToken = "test-token"

// fakeAnalytics records what the adapter sends and answers with canned data.
type fakeAnalytics struct {
	analyticsv1connect.UnimplementedIngestServiceHandler
	analyticsv1connect.UnimplementedBuildServiceHandler
	analyticsv1connect.UnimplementedReadServiceHandler

	authorization []string

	contractBatches [][]*analyticsv1.ContractSnapshot
	tenders         []*analyticsv1.TenderSnapshot

	queries       []*analyticsv1.QueryRequest
	exportRequest *analyticsv1.ExportRequest
	columns       []string
	rows          []*analyticsv1.Row

	steps       []*analyticsv1.StepSpec
	buildStatus analyticsv1.BuildStatus
	buildCalls  []string
	stepParams  map[string]map[string]float64
	failStep    string
	publishedAt *timestamppb.Timestamp
}

func (f *fakeAnalytics) IngestContracts(
	_ context.Context,
	request *connect.Request[analyticsv1.IngestContractsRequest],
) (*connect.Response[analyticsv1.IngestContractsResponse], error) {
	f.authorization = append(f.authorization, request.Header().Get("Authorization"))
	f.contractBatches = append(f.contractBatches, request.Msg.GetSnapshots())
	return connect.NewResponse(&analyticsv1.IngestContractsResponse{}), nil
}

func (f *fakeAnalytics) IngestTenderParticipants(
	_ context.Context,
	request *connect.Request[analyticsv1.IngestTenderParticipantsRequest],
) (*connect.Response[analyticsv1.IngestTenderParticipantsResponse], error) {
	f.tenders = append(f.tenders, request.Msg.GetSnapshots()...)
	return connect.NewResponse(&analyticsv1.IngestTenderParticipantsResponse{}), nil
}

func (f *fakeAnalytics) Query(
	_ context.Context,
	request *connect.Request[analyticsv1.QueryRequest],
) (*connect.Response[analyticsv1.QueryResponse], error) {
	f.queries = append(f.queries, request.Msg)
	return connect.NewResponse(&analyticsv1.QueryResponse{Columns: f.columns, Rows: f.rows, Total: 42}), nil
}

func (f *fakeAnalytics) Export(
	_ context.Context,
	request *connect.Request[analyticsv1.ExportRequest],
	stream *connect.ServerStream[analyticsv1.ExportResponse],
) error {
	f.authorization = append(f.authorization, request.Header().Get("Authorization"))
	f.exportRequest = request.Msg
	// One row per message with the header on the first only, so the adapter
	// has to read the whole stream and remember the columns.
	for i, row := range f.rows {
		message := &analyticsv1.ExportResponse{Rows: []*analyticsv1.Row{row}}
		if i == 0 {
			message.Columns = f.columns
		}
		if err := stream.Send(message); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeAnalytics) ListSteps(
	context.Context,
	*connect.Request[analyticsv1.ListStepsRequest],
) (*connect.Response[analyticsv1.ListStepsResponse], error) {
	return connect.NewResponse(&analyticsv1.ListStepsResponse{Steps: f.steps}), nil
}

func (f *fakeAnalytics) StartBuild(
	_ context.Context,
	request *connect.Request[analyticsv1.StartBuildRequest],
) (*connect.Response[analyticsv1.StartBuildResponse], error) {
	f.buildCalls = append(f.buildCalls, "start "+request.Msg.GetBuildId())
	return connect.NewResponse(&analyticsv1.StartBuildResponse{
		Build: &analyticsv1.Build{BuildId: request.Msg.GetBuildId(), Status: f.buildStatus},
	}), nil
}

func (f *fakeAnalytics) RunStep(
	_ context.Context,
	request *connect.Request[analyticsv1.RunStepRequest],
) (*connect.Response[analyticsv1.RunStepResponse], error) {
	f.buildCalls = append(f.buildCalls, "run "+request.Msg.GetStep())
	if request.Msg.GetStep() == f.failStep {
		return nil, connect.NewError(connect.CodeInternal, assert.AnError)
	}
	if f.stepParams == nil {
		f.stepParams = make(map[string]map[string]float64)
	}
	f.stepParams[request.Msg.GetStep()] = request.Msg.GetParams()
	return connect.NewResponse(&analyticsv1.RunStepResponse{}), nil
}

func (f *fakeAnalytics) PublishBuild(
	_ context.Context,
	request *connect.Request[analyticsv1.PublishBuildRequest],
) (*connect.Response[analyticsv1.PublishBuildResponse], error) {
	f.buildCalls = append(f.buildCalls, "publish "+request.Msg.GetBuildId())
	return connect.NewResponse(&analyticsv1.PublishBuildResponse{}), nil
}

func (f *fakeAnalytics) GetPublishedBuild(
	context.Context,
	*connect.Request[analyticsv1.GetPublishedBuildRequest],
) (*connect.Response[analyticsv1.GetPublishedBuildResponse], error) {
	if f.publishedAt == nil {
		return connect.NewResponse(&analyticsv1.GetPublishedBuildResponse{}), nil
	}
	return connect.NewResponse(&analyticsv1.GetPublishedBuildResponse{
		Build: &analyticsv1.Build{BuildId: "b1", PublishedAt: f.publishedAt},
	}), nil
}

func newTestClient(t *testing.T, fake *fakeAnalytics) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(analyticsv1connect.NewIngestServiceHandler(fake))
	mux.Handle(analyticsv1connect.NewBuildServiceHandler(fake))
	mux.Handle(analyticsv1connect.NewReadServiceHandler(fake))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL, testToken)
	require.NoError(t, err)
	return client
}

func integerCell(value int64) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Integer{Integer: value}}
}

func numberCell(value float64) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Number{Number: value}}
}

func textCell(value string) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Text{Text: value}}
}

// clause finds the clause of a request that constrains a column.
func clause(t *testing.T, clauses []*analyticsv1.Clause, column string) *analyticsv1.Clause {
	t.Helper()
	for _, candidate := range clauses {
		for _, condition := range candidate.GetAnyOf() {
			if condition.GetColumn() == column {
				return candidate
			}
		}
	}
	t.Fatalf("no clause on column %s in %v", column, clauses)
	return nil
}

func TestNewClientRejectsUnusableConfiguration(t *testing.T) {
	t.Parallel()

	for _, baseURL := range []string{"", "analytics:7100", "ftp://analytics"} {
		_, err := NewClient(baseURL, testToken)
		assert.Error(t, err, baseURL)
	}
	_, err := NewClient("http://analytics:7100", "")
	assert.Error(t, err)
}

func TestIngestContractsSendsWholeSnapshots(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	client := newTestClient(t, fake)

	source := contract.Contract{
		ID: 7, RootID: 7, TrdBuyID: 70, FinYear: 2025, RegionID: 3,
		CustomerBIN: "100", SupplierBIN: "200", ContractSum: 1500.5, Deleted: 1,
		// The portal sends Kazakhstan local time without an offset.
		LastUpdateDate: "2026-09-05 10:00:00",
		CrDate:         "2026-09-01T08:30:00+05:00",
		SignDate:       "not a date",
		Customer:       company.Company{PID: 1, BIN: "100", NameRu: "Заказчик", Customer: 1},
		Acts:           []contract.Act{{ID: 5, TypeAct: 2, ApproveDate: "2026-09-02"}},
		ContractPayments: []contract.Payment{
			{ID: 6, ActID: 5, PaySum: 10, PayDate: "2026-09-03 00:00:00"},
		},
		ContractUnits: []contract.Unit{
			{Plans: &contract.Plan{ID: 8, Amount: 99, IsActive: 1, RefEnstruCode: "code"}},
			{}, // a unit without a plan carries nothing to store
		},
	}
	require.NoError(t, client.IngestContracts(t.Context(), []contract.Contract{source}))

	require.Len(t, fake.contractBatches, 1)
	require.Len(t, fake.contractBatches[0], 1)
	snapshot := fake.contractBatches[0][0]
	assert.Equal(t, []string{"Bearer " + testToken}, fake.authorization)

	sent := snapshot.GetContract()
	assert.Equal(t, int64(7), sent.GetId())
	assert.Equal(t, int32(3), sent.GetRegionId())
	assert.InDelta(t, 1500.5, sent.GetContractSum(), 0)
	assert.True(t, sent.GetDeleted())
	assert.Equal(t, time.Date(2026, 9, 5, 5, 0, 0, 0, time.UTC), sent.GetLastUpdateDate().AsTime())
	assert.Equal(t, time.Date(2026, 9, 1, 3, 30, 0, 0, time.UTC), sent.GetCrdate().AsTime())
	assert.Nil(t, sent.GetSignDate(), "an unparseable date is sent as absent")
	assert.Nil(t, sent.GetEcEndDate())

	assert.Equal(t, "Заказчик", snapshot.GetCustomer().GetNameRu())
	assert.True(t, snapshot.GetCustomer().GetCustomer())
	assert.Nil(t, snapshot.GetSupplier(), "a company the source did not return is not sent")

	require.Len(t, snapshot.GetPlans(), 1)
	assert.Equal(t, int64(8), snapshot.GetPlans()[0].GetId())
	assert.True(t, snapshot.GetPlans()[0].GetIsActive())
	require.Len(t, snapshot.GetActs(), 1)
	assert.Equal(t, int64(2), snapshot.GetActs()[0].GetTypeAct())
	require.Len(t, snapshot.GetPayments(), 1)
	assert.Equal(t, int64(5), snapshot.GetPayments()[0].GetActId())
}

func TestIngestContractsSplitsLargePages(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	client := newTestClient(t, fake)

	contracts := make([]contract.Contract, ingestBatchSize+1)
	for i := range contracts {
		contracts[i].ID = int64(i + 1)
	}
	require.NoError(t, client.IngestContracts(t.Context(), contracts))

	require.Len(t, fake.contractBatches, 2)
	assert.Len(t, fake.contractBatches[0], ingestBatchSize)
	assert.Len(t, fake.contractBatches[1], 1)
}

func TestIngestTenderParticipantsSendsEmptyLists(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	client := newTestClient(t, fake)

	require.NoError(t, client.IngestTenderParticipants(t.Context(), 70, []contract.TenderParticipant{
		{ID: 1, SupplierID: 2, SupplierBIN: "200", SupplierName: "ТОО", DateApply: "2026-09-01 12:00:00"},
	}))
	require.NoError(t, client.IngestTenderParticipants(t.Context(), 71, nil))

	require.Len(t, fake.tenders, 2)
	assert.Equal(t, int64(70), fake.tenders[0].GetTrdBuyId())
	assert.Equal(t, "200", fake.tenders[0].GetParticipants()[0].GetSupplierBin())
	assert.Equal(t, int64(71), fake.tenders[1].GetTrdBuyId())
	assert.Empty(t, fake.tenders[1].GetParticipants())
}

func TestSuperDumpingListMapsFilterScopeAndSort(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{
		// The adapter reads cells by column name, whatever order they come in.
		columns: []string{"dumping_percentage", "id", "total_planned_sum", "total_contract_sum", "fakt_trade_name",
			"customer_bin", "supplier_bin", "region_id", "year", "contract_date"},
		rows: []*analyticsv1.Row{
			{Cells: []*analyticsv1.Cell{
				numberCell(55.5), integerCell(9), numberCell(200), numberCell(89), textCell("Аукцион"),
				textCell("100"), textCell("200"), integerCell(4), integerCell(2025),
				// 20:00 UTC on 30 June is already 1 July in Kazakhstan.
				{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC))}},
			}},
			{Cells: []*analyticsv1.Cell{numberCell(0), integerCell(10), {}, {}, {}, {}, {}, {}, {}, {}}},
		},
	}
	reads := newTestClient(t, fake).SuperDumpingReads()

	filter := export.GetIndicatorFilter{
		Limit: 50, Offset: 100,
		SortCriteria: []string{"dc.dumping_percentage DESC"},
		Regions:      region.Regions{region.FromInt32(4), region.FromInt32(7)},
		Years:        []int32{2025},
		Months:       []int32{7},
		TradeMethods: []string{"Аукцион"},
		SearchText:   export.SortOption{Customer: "акимат", SupplierBIN: "200", ID: "9", TenderID: "70"},
	}
	contracts, err := reads.List(t.Context(), filter)
	require.NoError(t, err)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "super_dumping", request.GetTable())
	assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
	assert.False(t, request.GetScope().GetAllRegions())
	assert.Equal(t, uint32(50), request.GetPage().GetLimit())
	assert.Equal(t, uint64(100), request.GetPage().GetOffset())
	require.Len(t, request.GetOrderBy(), 1)
	assert.Equal(t, "dumping_percentage", request.GetOrderBy()[0].GetColumn())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())

	where := request.GetWhere()
	year := clause(t, where, "year").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, year.GetOp())
	assert.Equal(t, int64(2025), year.GetValues()[0].GetInteger())
	month := clause(t, where, "contract_date").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_MONTH_IN, month.GetOp())
	assert.Equal(t, int64(7), month.GetValues()[0].GetInteger())
	assert.Equal(t, "Аукцион", clause(t, where, "fakt_trade_name").GetAnyOf()[0].GetValues()[0].GetText())

	customer := clause(t, where, "customer_name").GetAnyOf()
	require.Len(t, customer, 2, "customer search matches the BIN or the name")
	assert.Equal(t, "customer_bin", customer[0].GetColumn())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customer[1].GetOp())
	assert.Equal(t, "акимат", customer[1].GetValues()[0].GetText())

	assert.Equal(t, "200", clause(t, where, "supplier_bin").GetAnyOf()[0].GetValues()[0].GetText())
	id := clause(t, where, "id").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, id.GetOp())
	assert.Equal(t, "9", id.GetValues()[0].GetText())

	tender := clause(t, where, "trd_buy_id").GetAnyOf()
	require.Len(t, tender, 2, "a numeric tender search matches the number prefix or the exact identifier")
	assert.Equal(t, "trd_buy_number_anno", tender[0].GetColumn())
	assert.Equal(t, int64(70), tender[1].GetValues()[0].GetInteger())

	for _, candidate := range where {
		for _, condition := range candidate.GetAnyOf() {
			assert.NotEqual(t, "region_id", condition.GetColumn(), "regions travel in the scope only")
		}
	}

	require.Len(t, contracts, 2)
	first := contracts[0]
	assert.Equal(t, int64(9), first.ID)
	assert.InDelta(t, 55.5, first.DumpingPercentage, 0)
	assert.InDelta(t, 200, first.TotalPlannedSum, 0)
	assert.Equal(t, "Аукцион", first.FaktTradeName)
	assert.Equal(t, 4, first.RegionID)
	assert.Equal(t, 2025, first.Year)
	require.NotNil(t, first.LastContractDate)
	assert.Equal(t, "2025-07-01", *first.LastContractDate)
	assert.Nil(t, contracts[1].LastContractDate)
}

func TestTenderSearchThatIsNotANumberMatchesTheAnnouncementOnly(t *testing.T) {
	t.Parallel()
	clauses := contractClauses(export.GetIndicatorFilter{SearchText: export.SortOption{TenderID: "123-ОК"}})
	require.Len(t, clauses, 1)
	require.Len(t, clauses[0].GetAnyOf(), 1)
	assert.Equal(t, "trd_buy_number_anno", clauses[0].GetAnyOf()[0].GetColumn())
}

func TestScopeIsAllRegionsOnlyForUnrestrictedUsers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		regions region.Regions
		wantAll bool
	}{
		{"no regions means unrestricted", nil, true},
		{"unspecified means unrestricted", region.Regions{region.Unspecified}, true},
		{"assigned regions restrict", region.Regions{region.FromInt32(2)}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			scope := scopeOf(test.regions)
			assert.Equal(t, test.wantAll, scope.GetAllRegions())
			if !test.wantAll {
				assert.Equal(t, test.regions.ToInt32s(), scope.GetAllowed().GetRegionIds())
			}
		})
	}
}

func TestSuperDumpingFetchAllReadsTheWholeExportStream(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{
		columns: []string{"id"},
		rows: []*analyticsv1.Row{
			{Cells: []*analyticsv1.Cell{integerCell(1)}},
			{Cells: []*analyticsv1.Cell{integerCell(2)}},
			{Cells: []*analyticsv1.Cell{integerCell(3)}},
		},
	}
	reads := newTestClient(t, fake).SuperDumpingReads()

	contracts, err := reads.List(t.Context(), export.GetIndicatorFilter{
		IsFetchAll: true, Years: []int32{2024}, Regions: region.Regions{region.FromInt32(5)},
	})
	require.NoError(t, err)

	require.Len(t, contracts, 3)
	assert.Equal(t, int64(3), contracts[2].ID)
	assert.Empty(t, fake.queries)
	assert.Equal(t, int64(2024), clause(t, fake.exportRequest.GetWhere(), "year").GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Equal(t, []int32{5}, fake.exportRequest.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, []string{"Bearer " + testToken}, fake.authorization, "streaming calls are authenticated")
}

func TestSuperDumpingExportBatchCountAndFilterValues(t *testing.T) {
	t.Parallel()
	publishedAt := time.Date(2026, 10, 13, 18, 30, 0, 0, time.UTC)
	fake := &fakeAnalytics{columns: []string{"id"}, rows: []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(11)}}}}
	reads := newTestClient(t, fake).SuperDumpingReads()
	filter := export.GetIndicatorFilter{Regions: region.Regions{region.FromInt32(5)}}

	batch, err := reads.ListExportBatch(t.Context(), filter, 10, 500)
	require.NoError(t, err)
	assert.Len(t, batch, 1)
	after := clause(t, fake.queries[0].GetWhere(), "id").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, after.GetOp())
	assert.Equal(t, int64(10), after.GetValues()[0].GetInteger())
	assert.Equal(t, uint32(500), fake.queries[0].GetPage().GetLimit())
	assert.Empty(t, fake.queries[0].GetOrderBy(), "batches rely on the table's key order")
	numbers := fake.queries[1]
	assert.Equal(t, "contracts", numbers.GetTable(), "the table does not store contract numbers")
	assert.Equal(t, []string{"id", "contract_number_sys"}, numbers.GetColumns())
	fake.queries = fake.queries[:1]

	count, err := reads.Count(t.Context(), filter)
	require.NoError(t, err)
	assert.Equal(t, int64(42), count)
	assert.True(t, fake.queries[1].GetWithTotal())
	assert.Zero(t, fake.queries[1].GetPage().GetLimit(), "a count asks for no rows")
	assert.Equal(t, []int32{5}, fake.queries[1].GetScope().GetAllowed().GetRegionIds())

	fake.columns = []string{"year"}
	fake.rows = []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(2025)}}, {Cells: []*analyticsv1.Cell{integerCell(2024)}}}
	years, err := reads.AvailableYears(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2024}, years)
	yearsQuery := fake.queries[2]
	assert.True(t, yearsQuery.GetDistinct())
	assert.Equal(t, []string{"year"}, yearsQuery.GetColumns())
	assert.True(t, yearsQuery.GetScope().GetAllRegions())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, yearsQuery.GetOrderBy()[0].GetDirection())

	fake.columns = []string{"fakt_trade_name"}
	fake.rows = []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{textCell("")}}, {Cells: []*analyticsv1.Cell{textCell("Аукцион")}}}
	methods, err := reads.AvailableTradeMethods(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"Аукцион"}, methods, "an empty name is not a filter value")

	lastUpdatedAt, err := reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	assert.Nil(t, lastUpdatedAt, "nothing published yet")

	fake.publishedAt = timestamppb.New(publishedAt)
	lastUpdatedAt, err = reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	require.NotNil(t, lastUpdatedAt)
	assert.True(t, publishedAt.Equal(*lastUpdatedAt))
}

var twoSteps = []*analyticsv1.StepSpec{
	{Name: "snapshot"},
	{Name: "super_dumping", Requires: []string{"snapshot"}, Params: []string{"sum_threshold", "percentage_threshold"}},
}

var twoStepParams = StepParams{
	"super_dumping": {"sum_threshold": 1_000_000, "percentage_threshold": 20},
	// Parameters of a step the analytics service does not have are simply not used.
	"retired_step": {"x": 1},
}

func TestRunBuildRunsEveryStepThenPublishes(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{steps: twoSteps, buildStatus: analyticsv1.BuildStatus_BUILD_STATUS_OPEN}
	client := newTestClient(t, fake)

	require.NoError(t, client.RunBuild(t.Context(), "n1", twoStepParams))

	assert.Equal(t, []string{"start n1", "run snapshot", "run super_dumping", "publish n1"}, fake.buildCalls)
	assert.Empty(t, fake.stepParams["snapshot"])
	assert.Equal(t, map[string]float64{"sum_threshold": 1_000_000, "percentage_threshold": 20}, fake.stepParams["super_dumping"])
}

func TestRunBuildRefusesAStepWithoutItsParameters(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{steps: twoSteps, buildStatus: analyticsv1.BuildStatus_BUILD_STATUS_OPEN}
	client := newTestClient(t, fake)

	err := client.RunBuild(t.Context(), "n1", StepParams{"super_dumping": {"sum_threshold": 1}})
	require.ErrorContains(t, err, "percentage_threshold")
	assert.Empty(t, fake.buildCalls, "nothing is started when a parameter is missing")
}

func TestRunBuildLeavesAPublishedBuildAlone(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{steps: twoSteps, buildStatus: analyticsv1.BuildStatus_BUILD_STATUS_PUBLISHED}
	client := newTestClient(t, fake)

	require.NoError(t, client.RunBuild(t.Context(), "n1", twoStepParams))
	assert.Equal(t, []string{"start n1"}, fake.buildCalls)
}

func TestRunBuildDoesNotPublishAfterAFailedStep(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{steps: twoSteps, buildStatus: analyticsv1.BuildStatus_BUILD_STATUS_OPEN, failStep: "super_dumping"}
	client := newTestClient(t, fake)

	err := client.RunBuild(t.Context(), "n1", twoStepParams)
	require.ErrorContains(t, err, "super_dumping")
	assert.NotContains(t, fake.buildCalls, "publish n1")
}
