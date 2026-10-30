package argusservice_test

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/argusservice"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1/argusv1connect"
)

const testToken = "test-token-with-at-least-32-characters"

type clients struct {
	ingest  argusv1connect.IngestServiceClient
	build   argusv1connect.BuildServiceClient
	read    argusv1connect.ReadServiceClient
	baseURL string
}

// startArgus runs the whole service on a random port against a fresh
// database and returns clients authenticated as the API.
func startArgus(t *testing.T, retention int) clients {
	t.Helper()
	options := chtest.Options(t)
	cfg := argusservice.Config{
		AuthToken:          testToken,
		ClickHouseAddr:     options.Addr,
		ClickHouseUser:     options.Username,
		ClickHousePassword: options.Password,
		ClickHouseDatabase: options.Database,
		BuildRetention:     retention,
		OpenBuildTTL:       time.Hour,
		// Shutdown waits up to five seconds for connections the client dialed
		// but never used, which parallel subtests leave behind.
		ShutdownTimeout: 20 * time.Second,
	}

	listener, err := new(net.ListenConfig).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() {
		stopped <- argusservice.Serve(ctx, cfg, slog.New(slog.DiscardHandler), listener)
	}()
	t.Cleanup(func() {
		cancel()
		if err = <-stopped; err != nil {
			t.Errorf("argus stopped with: %v", err)
		}
	})

	baseURL := "http://" + listener.Addr().String()
	auth := connect.WithInterceptors(bearer(testToken))
	return clients{
		ingest:  argusv1connect.NewIngestServiceClient(http.DefaultClient, baseURL, auth),
		build:   argusv1connect.NewBuildServiceClient(http.DefaultClient, baseURL, auth),
		read:    argusv1connect.NewReadServiceClient(http.DefaultClient, baseURL, auth),
		baseURL: baseURL,
	}
}

// bearer authenticates unary and streaming calls with a token.
type bearer string

func (b bearer) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, request connect.AnyRequest) (connect.AnyResponse, error) {
		request.Header().Set("Authorization", "Bearer "+string(b))
		return next(ctx, request)
	}
}

func (b bearer) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		conn := next(ctx, spec)
		conn.RequestHeader().Set("Authorization", "Bearer "+string(b))
		return conn
	}
}

func (b bearer) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return next
}

func at(day int) *timestamppb.Timestamp {
	return timestamppb.New(time.Date(2025, 3, day, 6, 0, 0, 0, time.UTC))
}

// rootContract is a root contract of 100 000 with one planned item.
func rootContract(id int64, planned float64) *argusv1.ContractSnapshot {
	return &argusv1.ContractSnapshot{
		Contract: &argusv1.Contract{
			Id: id, RootId: id, LastUpdateDate: at(1), Crdate: at(1),
			ContractSum: 100_000, FinYear: 2025, RegionId: 1,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: "Открытый конкурс", TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-" + string(rune('A'+id%26)),
		},
		Plans:    []*argusv1.ContractPlan{{Id: id * 10, Amount: planned, IsActive: true}},
		Customer: &argusv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &argusv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
}

func (c clients) ingestContracts(t *testing.T, snapshots ...*argusv1.ContractSnapshot) {
	t.Helper()
	_, err := c.ingest.IngestContracts(context.Background(),
		connect.NewRequest(&argusv1.IngestContractsRequest{Snapshots: snapshots}))
	if err != nil {
		t.Fatalf("ingest contracts: %v", err)
	}
}

var defaultParams = map[string]float64{"sum_threshold": 50_000, "percentage_threshold": 30}

// validParams are values for parameters that 1 is not a valid value of.
var validParams = map[string]float64{"through_year": 2025, "through_month": 12}

// publish runs a complete build and publishes it.
func (c clients) publish(t *testing.T, buildID string) {
	t.Helper()
	ctx := context.Background()
	if _, err := c.build.StartBuild(ctx, connect.NewRequest(&argusv1.StartBuildRequest{BuildId: buildID})); err != nil {
		t.Fatalf("start build: %v", err)
	}
	listed, err := c.build.ListSteps(ctx, connect.NewRequest(&argusv1.ListStepsRequest{}))
	if err != nil {
		t.Fatalf("list steps: %v", err)
	}
	for _, step := range listed.Msg.GetSteps() {
		request := &argusv1.RunStepRequest{BuildId: buildID, Step: step.GetName()}
		if step.GetName() == "super_dumping" {
			request.Params = defaultParams
		} else if len(step.GetParams()) > 0 {
			// These tests read super dumping only; the other steps just have
			// to run, so each of their parameters gets a neutral value.
			request.Params = make(map[string]float64, len(step.GetParams()))
			for _, name := range step.GetParams() {
				request.Params[name] = 1
				if value, ok := validParams[name]; ok {
					request.Params[name] = value
				}
			}
		}
		if _, err = c.build.RunStep(ctx, connect.NewRequest(request)); err != nil {
			t.Fatalf("run %s: %v", step.GetName(), err)
		}
	}
	if _, err = c.build.PublishBuild(ctx, connect.NewRequest(&argusv1.PublishBuildRequest{BuildId: buildID})); err != nil {
		t.Fatalf("publish build: %v", err)
	}
}

var everywhere = &argusv1.Scope{Regions: &argusv1.Scope_AllRegions{AllRegions: true}}

func regions(ids ...int32) *argusv1.Scope {
	return &argusv1.Scope{Regions: &argusv1.Scope_Allowed{Allowed: &argusv1.RegionList{RegionIds: ids}}}
}

func integers(values ...int64) []*argusv1.Value {
	converted := make([]*argusv1.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, &argusv1.Value{Kind: &argusv1.Value_Integer{Integer: value}})
	}
	return converted
}

func texts(values ...string) []*argusv1.Value {
	converted := make([]*argusv1.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, &argusv1.Value{Kind: &argusv1.Value_Text{Text: value}})
	}
	return converted
}

// where builds one clause per condition: all of them must hold.
func where(conditions ...*argusv1.Condition) []*argusv1.Clause {
	clauses := make([]*argusv1.Clause, 0, len(conditions))
	for _, condition := range conditions {
		clauses = append(clauses, &argusv1.Clause{AnyOf: []*argusv1.Condition{condition}})
	}
	return clauses
}

func cond(column string, op argusv1.Operator, values []*argusv1.Value) *argusv1.Condition {
	return &argusv1.Condition{Column: column, Op: op, Values: values}
}

// query reads super_dumping; a request without a page gets a large one.
func (c clients) query(t *testing.T, request *argusv1.QueryRequest) *argusv1.QueryResponse {
	t.Helper()
	if request.GetTable() == "" {
		request.Table = "super_dumping"
	}
	if request.GetPage() == nil {
		request.Page = &argusv1.Page{Limit: 100}
	}
	response, err := c.read.Query(context.Background(), connect.NewRequest(request))
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	return response.Msg
}

// column returns the cells of one column of a response.
func column(t *testing.T, response *argusv1.QueryResponse, name string) []*argusv1.Cell {
	t.Helper()
	index := slices.Index(response.GetColumns(), name)
	if index < 0 {
		t.Fatalf("response has no column %q: %v", name, response.GetColumns())
	}
	cells := make([]*argusv1.Cell, 0, len(response.GetRows()))
	for _, row := range response.GetRows() {
		cells = append(cells, row.GetCells()[index])
	}
	return cells
}

func ids(t *testing.T, response *argusv1.QueryResponse) []int64 {
	t.Helper()
	var result []int64
	for _, cell := range column(t, response, "id") {
		result = append(result, cell.GetInteger())
	}
	return result
}

func wantCode(t *testing.T, err error, code connect.Code) {
	t.Helper()
	if connect.CodeOf(err) != code {
		t.Fatalf("got %v, want code %s", err, code)
	}
}

func TestSuperDumpingSelectsContractsFarBelowPlan(t *testing.T) {
	t.Parallel()
	c := startArgus(t, 3)

	dumped := rootContract(1, 200_000) // 50% below plan
	// Exactly 30% below plan. In binary floating point this computes as
	// 29.999999999999993% and would be missed.
	borderline := rootContract(2, 100_000.70)
	borderline.Contract.ContractSum = 70_000.49
	belowThreshold := rootContract(3, 120_000) // 16.7% below plan
	abovePlan := rootContract(4, 90_000)

	small := rootContract(5, 200_000)
	small.Contract.ContractSum = 10_000
	smallButPaid := rootContract(6, 200_000)
	smallButPaid.Contract.ContractSum = 10_000
	smallButPaid.Contract.FaktSum = 60_000

	amendment := rootContract(7, 200_000)
	amendment.Contract.RootId = 1
	amendment.Contract.ParentId = 1
	deleted := rootContract(8, 200_000)
	deleted.Contract.Deleted = true

	// Only active, non-deleted, positive planned items count towards the plan.
	inactivePlans := rootContract(9, 100_000)
	inactivePlans.Plans = append(inactivePlans.Plans,
		&argusv1.ContractPlan{Id: 91, Amount: 500_000, IsActive: false},
		&argusv1.ContractPlan{Id: 92, Amount: 500_000, IsActive: true, IsDeleted: true},
		&argusv1.ContractPlan{Id: 93, Amount: -500_000, IsActive: true},
	)
	splitPlans := rootContract(10, 120_000)
	splitPlans.Plans = append(splitPlans.Plans, &argusv1.ContractPlan{Id: 101, Amount: 80_000, IsActive: true})

	c.ingestContracts(t, dumped, borderline, belowThreshold, abovePlan, small, smallButPaid,
		amendment, deleted, inactivePlans, splitPlans)
	c.publish(t, "b1")

	response := c.query(t, &argusv1.QueryRequest{Scope: everywhere, WithTotal: true})
	if got, want := ids(t, response), []int64{1, 2, 6, 10}; !slices.Equal(got, want) {
		t.Fatalf("selected contracts %v, want %v", got, want)
	}
	if response.GetTotal() != 4 {
		t.Fatalf("total %d, want 4", response.GetTotal())
	}
	if response.GetBuild().GetBuildId() != "b1" || response.GetPublishedAt() == nil {
		t.Fatalf("response does not name its build: %v", response)
	}

	percentages := column(t, response, "dumping_percentage")
	if percentages[0].GetNumber() != 50 || percentages[1].GetNumber() != 30 {
		t.Errorf("percentages: %v, %v", percentages[0], percentages[1])
	}
	if got := column(t, response, "total_planned_sum")[0].GetNumber(); got != 200_000 {
		t.Errorf("planned sum: %v", got)
	}
	if got := column(t, response, "customer_name")[0].GetText(); got != "Акимат" {
		t.Errorf("customer name: %q", got)
	}
	if got := column(t, response, "contract_date")[0].GetTime().AsTime(); !got.Equal(at(1).AsTime()) {
		t.Errorf("contract date: %v", got)
	}
}

func TestQueryFiltersSortsAndPages(t *testing.T) {
	t.Parallel()
	c := startArgus(t, 3)

	north := rootContract(1, 200_000)
	north.Contract.RegionId = 1
	south := rootContract(2, 400_000)
	south.Contract.RegionId = 2
	south.Contract.FinYear = 2024
	south.Contract.FaktTradeName = "Из одного источника"
	south.Contract.SupplierBin = "300000000009"
	south.Supplier = &argusv1.Company{Pid: 3, Bin: "300000000009", NameRu: "ТОО Василёк"}
	// 2025-06-30 20:00 UTC is already July in Kazakhstan.
	east := rootContract(3, 1_000_000)
	east.Contract.RegionId = 3
	east.Contract.Crdate = timestamppb.New(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC))

	c.ingestContracts(t, north, south, east)
	c.publish(t, "b1")

	in, contains, startsWith := argusv1.Operator_OPERATOR_IN, argusv1.Operator_OPERATOR_CONTAINS, argusv1.Operator_OPERATOR_STARTS_WITH
	tests := []struct {
		name    string
		request *argusv1.QueryRequest
		want    []int64
	}{
		{"scope limits regions", &argusv1.QueryRequest{Scope: regions(1, 3)}, []int64{1, 3}},
		{"conditions are intersected with the scope", &argusv1.QueryRequest{
			Scope: regions(1, 3), Where: where(cond("region_id", in, integers(2, 3))),
		}, []int64{3}},
		{"integer in", &argusv1.QueryRequest{Scope: everywhere, Where: where(cond("year", in, integers(2024)))}, []int64{2}},
		{"not in", &argusv1.QueryRequest{
			Scope: everywhere, Where: where(cond("year", argusv1.Operator_OPERATOR_NOT_IN, integers(2024))),
		}, []int64{1, 3}},
		{"month in Kazakhstan time", &argusv1.QueryRequest{
			Scope: everywhere, Where: where(cond("contract_date", argusv1.Operator_OPERATOR_MONTH_IN, integers(7))),
		}, []int64{3}},
		{"text in", &argusv1.QueryRequest{
			Scope: everywhere, Where: where(cond("fakt_trade_name", in, texts("Из одного источника"))),
		}, []int64{2}},
		{"contains ignores case", &argusv1.QueryRequest{
			Scope: everywhere, Where: where(cond("supplier_name", contains, texts("ВАСИЛЁК"))),
		}, []int64{2}},
		{"any of several conditions", &argusv1.QueryRequest{
			Scope: everywhere, Where: []*argusv1.Clause{{AnyOf: []*argusv1.Condition{
				cond("supplier_bin", contains, texts("0000009")),
				cond("supplier_name", contains, texts("нет такого")),
			}}},
		}, []int64{2}},
		{"search text is not a pattern", &argusv1.QueryRequest{
			Scope: everywhere, Where: where(cond("supplier_name", contains, texts("%"))),
		}, nil},
		{"prefix of a number", &argusv1.QueryRequest{
			Scope: everywhere, Where: where(cond("trd_buy_id", startsWith, texts("9003"))),
		}, []int64{3}},
		{"prefix of text ignores case", &argusv1.QueryRequest{
			Scope: everywhere, Where: where(cond("trd_buy_number_anno", startsWith, texts("anno-b"))),
		}, []int64{1}},
		{"greater", &argusv1.QueryRequest{
			Scope: everywhere, Where: where(cond("id", argusv1.Operator_OPERATOR_GREATER, integers(1))),
		}, []int64{2, 3}},
		{"number range", &argusv1.QueryRequest{
			Scope: everywhere, Where: where(
				cond("dumping_percentage", argusv1.Operator_OPERATOR_GREATER_OR_EQUAL, integers(50)),
				cond("dumping_percentage", argusv1.Operator_OPERATOR_LESS, integers(90)),
			),
		}, []int64{1, 2}},
		{"sorted descending", &argusv1.QueryRequest{
			Scope:   everywhere,
			OrderBy: []*argusv1.Order{{Column: "dumping_percentage", Direction: argusv1.SortDirection_SORT_DIRECTION_DESC}},
		}, []int64{3, 2, 1}},
		{"second page", &argusv1.QueryRequest{Scope: everywhere, Page: &argusv1.Page{Limit: 2, Offset: 2}}, []int64{3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := ids(t, c.query(t, test.request)); !slices.Equal(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}

	t.Run("total without rows", func(t *testing.T) {
		t.Parallel()
		response := c.query(t, &argusv1.QueryRequest{Scope: regions(1, 2), Page: &argusv1.Page{}, WithTotal: true})
		if response.GetTotal() != 2 || len(response.GetRows()) != 0 {
			t.Fatalf("total %d with %d rows, want 2 with 0", response.GetTotal(), len(response.GetRows()))
		}
	})

	t.Run("distinct values of a column follow the scope", func(t *testing.T) {
		t.Parallel()
		response := c.query(t, &argusv1.QueryRequest{
			Scope: regions(1, 2), Columns: []string{"year"}, Distinct: true, WithTotal: true,
			OrderBy: []*argusv1.Order{{Column: "year", Direction: argusv1.SortDirection_SORT_DIRECTION_DESC}},
		})
		var years []int64
		for _, cell := range column(t, response, "year") {
			years = append(years, cell.GetInteger())
		}
		if !slices.Equal(years, []int64{2025, 2024}) || response.GetTotal() != 2 {
			t.Fatalf("years %v, total %d", years, response.GetTotal())
		}
	})

	t.Run("selected columns only", func(t *testing.T) {
		t.Parallel()
		response := c.query(t, &argusv1.QueryRequest{Scope: everywhere, Columns: []string{"supplier_bin", "id"}})
		if !slices.Equal(response.GetColumns(), []string{"supplier_bin", "id"}) || len(response.GetRows()[0].GetCells()) != 2 {
			t.Fatalf("columns %v", response.GetColumns())
		}
	})

	t.Run("export streams the scope in order", func(t *testing.T) {
		t.Parallel()
		stream, err := c.read.Export(context.Background(), connect.NewRequest(&argusv1.ExportRequest{
			Table: "super_dumping", Scope: regions(2, 3), Columns: []string{"id"},
		}))
		if err != nil {
			t.Fatal(err)
		}
		var exported []int64
		var columns []string
		for stream.Receive() {
			columns = append(columns, stream.Msg().GetColumns()...)
			for _, row := range stream.Msg().GetRows() {
				exported = append(exported, row.GetCells()[0].GetInteger())
			}
		}
		if err = stream.Err(); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(exported, []int64{2, 3}) || !slices.Equal(columns, []string{"id"}) {
			t.Fatalf("exported %v with columns %v", exported, columns)
		}
	})

	invalid := []struct {
		name    string
		request *argusv1.QueryRequest
	}{
		{"unknown table", &argusv1.QueryRequest{Table: "no_such_table", Scope: everywhere}},
		{"unknown column", &argusv1.QueryRequest{Scope: everywhere, Columns: []string{"id; DROP"}}},
		{"unknown condition column", &argusv1.QueryRequest{Scope: everywhere, Where: where(cond("secret", in, integers(1)))}},
		{"unknown sort column", &argusv1.QueryRequest{Scope: everywhere, OrderBy: []*argusv1.Order{{Column: "1"}}}},
		{"value of another type", &argusv1.QueryRequest{Scope: everywhere, Where: where(cond("year", in, texts("2024")))}},
		{"operator that does not apply", &argusv1.QueryRequest{Scope: everywhere, Where: where(cond("year", contains, texts("2")))}},
		{"condition without values", &argusv1.QueryRequest{Scope: everywhere, Where: where(cond("year", in, nil))}},
		{"page too large", &argusv1.QueryRequest{Scope: everywhere, Page: &argusv1.Page{Limit: 1001}}},
		{"neither rows nor total", &argusv1.QueryRequest{Scope: everywhere, Page: &argusv1.Page{}}},
	}
	for _, test := range invalid {
		t.Run("rejects "+test.name, func(t *testing.T) {
			t.Parallel()
			if test.request.GetTable() == "" {
				test.request.Table = "super_dumping"
			}
			if test.request.GetPage() == nil {
				test.request.Page = &argusv1.Page{Limit: 10}
			}
			_, err := c.read.Query(context.Background(), connect.NewRequest(test.request))
			wantCode(t, err, connect.CodeInvalidArgument)
		})
	}
}

func TestBuildReadsTheLatestSnapshotOfEachContract(t *testing.T) {
	t.Parallel()
	c := startArgus(t, 3)

	original := rootContract(1, 200_000)
	// The amended snapshot drops the contract out of the indicator and
	// replaces its plans as a whole.
	amended := rootContract(1, 110_000)
	amended.Contract.LastUpdateDate = at(5)
	// A snapshot fetched later but modified earlier must not win.
	stale := rootContract(1, 900_000)
	stale.Contract.LastUpdateDate = at(3)

	c.ingestContracts(t, original)
	c.ingestContracts(t, amended)
	c.ingestContracts(t, stale)
	c.ingestContracts(t, rootContract(2, 200_000))
	c.publish(t, "b1")

	if got := ids(t, c.query(t, &argusv1.QueryRequest{Scope: everywhere})); !slices.Equal(got, []int64{2}) {
		t.Fatalf("got %v, want [2]: contract 1 must be read from its latest snapshot", got)
	}
}

func TestQueriesReadThePublishedBuildOnly(t *testing.T) {
	t.Parallel()
	c := startArgus(t, 3)
	ctx := context.Background()

	_, err := c.read.Query(ctx, connect.NewRequest(&argusv1.QueryRequest{
		Table: "super_dumping", Scope: everywhere, Page: &argusv1.Page{Limit: 10},
	}))
	wantCode(t, err, connect.CodeFailedPrecondition)

	c.ingestContracts(t, rootContract(1, 200_000))
	c.publish(t, "b1")

	// Facts ingested and builds computed after the publish stay invisible
	// until they are published themselves.
	c.ingestContracts(t, rootContract(2, 200_000))
	if _, err = c.build.StartBuild(ctx, connect.NewRequest(&argusv1.StartBuildRequest{BuildId: "b2"})); err != nil {
		t.Fatal(err)
	}
	if _, err = c.build.RunStep(ctx, connect.NewRequest(&argusv1.RunStepRequest{BuildId: "b2", Step: "snapshot"})); err != nil {
		t.Fatal(err)
	}
	response := c.query(t, &argusv1.QueryRequest{Scope: everywhere})
	if got := ids(t, response); !slices.Equal(got, []int64{1}) || response.GetBuild().GetBuildId() != "b1" {
		t.Fatalf("before publishing b2: got %v from %s", got, response.GetBuild().GetBuildId())
	}

	_, err = c.build.PublishBuild(ctx, connect.NewRequest(&argusv1.PublishBuildRequest{BuildId: "b2"}))
	wantCode(t, err, connect.CodeFailedPrecondition)

	c.publish(t, "b2")
	response = c.query(t, &argusv1.QueryRequest{Scope: everywhere})
	if got := ids(t, response); !slices.Equal(got, []int64{1, 2}) || response.GetBuild().GetBuildId() != "b2" {
		t.Fatalf("after publishing b2: got %v from %s", got, response.GetBuild().GetBuildId())
	}
}

func TestReadsPinnedToABuildIgnoreLaterPublishes(t *testing.T) {
	t.Parallel()
	c := startArgus(t, 3)
	ctx := context.Background()

	c.ingestContracts(t, rootContract(1, 200_000))
	c.publish(t, "b1")
	c.ingestContracts(t, rootContract(2, 200_000))
	c.publish(t, "b2")

	pinned := c.query(t, &argusv1.QueryRequest{Scope: everywhere, BuildId: "b1"})
	if got := ids(t, pinned); !slices.Equal(got, []int64{1}) || pinned.GetBuild().GetBuildId() != "b1" {
		t.Fatalf("pinned to b1: got %v from %s", got, pinned.GetBuild().GetBuildId())
	}
	stream, err := c.read.Export(ctx, connect.NewRequest(&argusv1.ExportRequest{
		Table: "super_dumping", Scope: everywhere, BuildId: "b1",
	}))
	if err != nil {
		t.Fatal(err)
	}
	exported := 0
	for stream.Receive() {
		exported += len(stream.Msg().GetRows())
	}
	if err = stream.Err(); err != nil || exported != 1 {
		t.Fatalf("export pinned to b1: %d rows, %v", exported, err)
	}
	if latest := c.query(t, &argusv1.QueryRequest{Scope: everywhere}); !slices.Equal(ids(t, latest), []int64{1, 2}) {
		t.Fatalf("unpinned: got %v", ids(t, latest))
	}

	// Only a published build that still exists can be named.
	if _, err = c.build.StartBuild(ctx, connect.NewRequest(&argusv1.StartBuildRequest{BuildId: "b3"})); err != nil {
		t.Fatal(err)
	}
	for _, buildID := range []string{"b3", "missing"} {
		_, err = c.read.Query(ctx, connect.NewRequest(&argusv1.QueryRequest{
			Table: "super_dumping", Scope: everywhere, BuildId: buildID, Page: &argusv1.Page{Limit: 10},
		}))
		wantCode(t, err, connect.CodeNotFound)
	}
}

func TestBuildLifecycleRules(t *testing.T) {
	t.Parallel()
	c := startArgus(t, 3)
	ctx := context.Background()

	listed, err := c.build.ListSteps(ctx, connect.NewRequest(&argusv1.ListStepsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	steps := listed.Msg.GetSteps()
	if len(steps) < 2 || steps[0].GetName() != "snapshot" {
		t.Fatalf("steps: %v", steps)
	}
	position := make(map[string]int, len(steps))
	for i, step := range steps {
		for _, required := range step.GetRequires() {
			if before, known := position[required]; !known || before >= i {
				t.Errorf("%s requires %s, which is not listed before it", step.GetName(), required)
			}
		}
		position[step.GetName()] = i
	}

	_, err = c.build.StartBuild(ctx, connect.NewRequest(&argusv1.StartBuildRequest{BuildId: "Not Valid"}))
	wantCode(t, err, connect.CodeInvalidArgument)

	_, err = c.build.RunStep(ctx, connect.NewRequest(&argusv1.RunStepRequest{BuildId: "missing", Step: "snapshot"}))
	wantCode(t, err, connect.CodeNotFound)

	if _, err = c.build.StartBuild(ctx, connect.NewRequest(&argusv1.StartBuildRequest{BuildId: "b1"})); err != nil {
		t.Fatal(err)
	}
	again, err := c.build.StartBuild(ctx, connect.NewRequest(&argusv1.StartBuildRequest{BuildId: "b1"}))
	if err != nil || again.Msg.GetBuild().GetStatus() != argusv1.BuildStatus_BUILD_STATUS_OPEN {
		t.Fatalf("starting an existing build: %v, %v", again, err)
	}

	_, err = c.build.RunStep(ctx, connect.NewRequest(&argusv1.RunStepRequest{
		BuildId: "b1", Step: "super_dumping", Params: defaultParams,
	}))
	wantCode(t, err, connect.CodeFailedPrecondition) // the snapshot has not run

	_, err = c.build.RunStep(ctx, connect.NewRequest(&argusv1.RunStepRequest{BuildId: "b1", Step: "no_such_step"}))
	wantCode(t, err, connect.CodeInvalidArgument)

	if _, err = c.build.RunStep(ctx, connect.NewRequest(&argusv1.RunStepRequest{BuildId: "b1", Step: "snapshot"})); err != nil {
		t.Fatal(err)
	}
	for _, params := range []map[string]float64{
		nil,
		{"sum_threshold": 1},
		{"sum_threshold": 1, "percentage_threshold": 2, "extra": 3},
	} {
		_, err = c.build.RunStep(ctx, connect.NewRequest(&argusv1.RunStepRequest{BuildId: "b1", Step: "super_dumping", Params: params}))
		wantCode(t, err, connect.CodeInvalidArgument)
	}

	c.publish(t, "b1")

	_, err = c.build.RunStep(ctx, connect.NewRequest(&argusv1.RunStepRequest{BuildId: "b1", Step: "snapshot"}))
	wantCode(t, err, connect.CodeFailedPrecondition)

	published, err := c.build.GetPublishedBuild(ctx, connect.NewRequest(&argusv1.GetPublishedBuildRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	build := published.Msg.GetBuild()
	if build.GetBuildId() != "b1" || build.GetStatus() != argusv1.BuildStatus_BUILD_STATUS_PUBLISHED || len(build.GetSteps()) != len(steps) {
		t.Fatalf("published build: %v", build)
	}
	for _, step := range build.GetSteps() {
		if step.GetStatus() != argusv1.StepStatus_STEP_STATUS_SUCCEEDED || step.GetFinishedAt() == nil {
			t.Errorf("step %s: %v", step.GetStep(), step)
		}
	}
}

func TestRetentionDropsOldBuilds(t *testing.T) {
	t.Parallel()
	c := startArgus(t, 2)
	ctx := context.Background()

	c.ingestContracts(t, rootContract(1, 200_000))
	for _, buildID := range []string{"b1", "b2", "b3"} {
		c.publish(t, buildID)
	}

	_, err := c.build.GetBuild(ctx, connect.NewRequest(&argusv1.GetBuildRequest{BuildId: "b1"}))
	wantCode(t, err, connect.CodeNotFound)
	for _, buildID := range []string{"b2", "b3"} {
		if _, err = c.build.GetBuild(ctx, connect.NewRequest(&argusv1.GetBuildRequest{BuildId: buildID})); err != nil {
			t.Errorf("build %s should be retained: %v", buildID, err)
		}
	}
	// A dropped identifier is not reused: it named different data.
	_, err = c.build.StartBuild(ctx, connect.NewRequest(&argusv1.StartBuildRequest{BuildId: "b1"}))
	wantCode(t, err, connect.CodeInvalidArgument)
}

func TestRequestsWithoutScopeOrTokenAreRejected(t *testing.T) {
	t.Parallel()
	c := startArgus(t, 3)
	ctx := context.Background()
	c.ingestContracts(t, rootContract(1, 200_000))
	c.publish(t, "b1")

	receive := func(stream *connect.ServerStreamForClient[argusv1.ExportResponse], err error) error {
		if err != nil {
			return err
		}
		stream.Receive()
		return stream.Err()
	}

	for _, scope := range []*argusv1.Scope{nil, {}, regions()} {
		_, err := c.read.Query(ctx, connect.NewRequest(&argusv1.QueryRequest{
			Table: "super_dumping", Scope: scope, Page: &argusv1.Page{Limit: 10},
		}))
		wantCode(t, err, connect.CodeInvalidArgument)

		err = receive(c.read.Export(ctx, connect.NewRequest(&argusv1.ExportRequest{Table: "super_dumping", Scope: scope})))
		wantCode(t, err, connect.CodeInvalidArgument)
	}

	anonymous := argusv1connect.NewReadServiceClient(http.DefaultClient, c.baseURL)
	_, err := anonymous.Query(ctx, connect.NewRequest(&argusv1.QueryRequest{
		Table: "super_dumping", Scope: everywhere, Page: &argusv1.Page{Limit: 10},
	}))
	wantCode(t, err, connect.CodeUnauthenticated)

	err = receive(anonymous.Export(ctx, connect.NewRequest(&argusv1.ExportRequest{Table: "super_dumping", Scope: everywhere})))
	wantCode(t, err, connect.CodeUnauthenticated)

	wrongToken := connect.WithInterceptors(bearer(strings.Repeat("x", len(testToken))))
	_, err = argusv1connect.NewIngestServiceClient(http.DefaultClient, c.baseURL, wrongToken).
		IngestContracts(ctx, connect.NewRequest(&argusv1.IngestContractsRequest{}))
	wantCode(t, err, connect.CodeUnauthenticated)
}
