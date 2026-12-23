package analytics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1/analyticsv1connect"
)

// tablesFake is an analytics service that answers each read with the rows of the table
// it names and pages them like the analytics service does, for adapters that read several
// tables or more rows than one page holds. It does not evaluate conditions;
// answer chooses the rows of a query when they depend on the request.
type tablesFake struct {
	analyticsv1connect.UnimplementedBuildServiceHandler
	analyticsv1connect.UnimplementedReadServiceHandler

	tables      map[string]tableRows
	answer      func(*analyticsv1.QueryRequest) tableRows
	publishedAt *timestamppb.Timestamp

	mu      sync.Mutex
	queries []*analyticsv1.QueryRequest
	exports []*analyticsv1.ExportRequest
	// aggregates are the requests of Aggregate, which counts the distinct
	// identifiers among the matching rows of its table as one group.
	aggregates []*analyticsv1.AggregateRequest
}

// tableRows is the content of a table: one map of column to cell per row. A
// column a row leaves out is a missing value.
type tableRows []map[string]*analyticsv1.Cell

func (rows tableRows) columns() []string {
	var columns []string
	for _, row := range rows {
		for column := range row {
			if !slices.Contains(columns, column) {
				columns = append(columns, column)
			}
		}
	}
	sort.Strings(columns)
	return columns
}

func (rows tableRows) proto(columns []string) []*analyticsv1.Row {
	converted := make([]*analyticsv1.Row, 0, len(rows))
	for _, row := range rows {
		cells := make([]*analyticsv1.Cell, 0, len(columns))
		for _, column := range columns {
			cell := row[column]
			if cell == nil {
				cell = &analyticsv1.Cell{}
			}
			cells = append(cells, cell)
		}
		converted = append(converted, &analyticsv1.Row{Cells: cells})
	}
	return converted
}

func (f *tablesFake) Aggregate(
	_ context.Context,
	request *connect.Request[analyticsv1.AggregateRequest],
) (*connect.Response[analyticsv1.AggregateResponse], error) {
	f.mu.Lock()
	f.aggregates = append(f.aggregates, request.Msg)
	f.mu.Unlock()
	rows := f.answer(&analyticsv1.QueryRequest{Table: request.Msg.GetTable(), Where: request.Msg.GetWhere()})
	distinct := make(map[int64]struct{})
	for _, row := range rows {
		distinct[row["id"].GetInteger()] = struct{}{}
	}
	response := &analyticsv1.AggregateResponse{Columns: []string{request.Msg.GetMeasures()[0].GetName()}}
	if len(distinct) > 0 {
		response.Rows = []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(int64(len(distinct)))}}}
	}
	return connect.NewResponse(response), nil
}

func (f *tablesFake) Query(
	_ context.Context,
	request *connect.Request[analyticsv1.QueryRequest],
) (*connect.Response[analyticsv1.QueryResponse], error) {
	f.mu.Lock()
	f.queries = append(f.queries, request.Msg)
	f.mu.Unlock()
	rows := f.tables[request.Msg.GetTable()]
	if f.answer != nil {
		rows = f.answer(request.Msg)
	}
	total := uint64(len(rows))
	page := request.Msg.GetPage()
	rows = rows[min(page.GetOffset(), total):]
	rows = rows[:min(uint64(page.GetLimit()), uint64(len(rows)))]
	columns := rows.columns()
	return connect.NewResponse(&analyticsv1.QueryResponse{
		Columns: columns, Rows: rows.proto(columns), Total: total, PublishedAt: f.publishedAt,
	}), nil
}

func (f *tablesFake) Export(
	_ context.Context,
	request *connect.Request[analyticsv1.ExportRequest],
	stream *connect.ServerStream[analyticsv1.ExportResponse],
) error {
	f.mu.Lock()
	f.exports = append(f.exports, request.Msg)
	f.mu.Unlock()
	rows := f.tables[request.Msg.GetTable()]
	if len(rows) == 0 {
		return nil
	}
	columns := rows.columns()
	return stream.Send(&analyticsv1.ExportResponse{Columns: columns, Rows: rows.proto(columns)})
}

func (f *tablesFake) GetPublishedBuild(
	context.Context,
	*connect.Request[analyticsv1.GetPublishedBuildRequest],
) (*connect.Response[analyticsv1.GetPublishedBuildResponse], error) {
	return connect.NewResponse(&analyticsv1.GetPublishedBuildResponse{
		Build: &analyticsv1.Build{BuildId: "b1", PublishedAt: f.publishedAt},
	}), nil
}

func newTablesClient(t *testing.T, fake *tablesFake) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(analyticsv1connect.NewBuildServiceHandler(fake))
	mux.Handle(analyticsv1connect.NewReadServiceHandler(fake))
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL, testToken)
	require.NoError(t, err)
	return client
}

// clausesOn returns the clauses of a request that constrain a column.
func clausesOn(clauses []*analyticsv1.Clause, column string) []*analyticsv1.Clause {
	var found []*analyticsv1.Clause
	for _, candidate := range clauses {
		for _, condition := range candidate.GetAnyOf() {
			if condition.GetColumn() == column {
				found = append(found, candidate)
				break
			}
		}
	}
	return found
}

func partnershipIntensityRow(id int64, customerBIN, supplierBIN string, share float64) map[string]*analyticsv1.Cell {
	return map[string]*analyticsv1.Cell{
		"id":                  integerCell(id),
		"missing_bins":        {Kind: &analyticsv1.Cell_Flag{Flag: supplierBIN == ""}},
		"customer_bin":        textCell(customerBIN),
		"customer_name":       textCell("Акимат"),
		"supplier_bin":        textCell(supplierBIN),
		"supplier_name":       textCell("ТОО Ромашка"),
		"year":                integerCell(2025),
		"count":               integerCell(12),
		"customer_percentage": numberCell(share),
		"supplier_percentage": numberCell(0.25),
		"customer_total":      integerCell(16),
		"supplier_total":      integerCell(48),
		"region_id":           integerCell(4),
	}
}

type partnershipIntensitySorted struct {
	column     string
	descending bool
}

func partnershipIntensitySortedBy(orderBy []*analyticsv1.Order) []partnershipIntensitySorted {
	var sorted []partnershipIntensitySorted
	for _, term := range orderBy {
		sorted = append(sorted, partnershipIntensitySorted{
			term.GetColumn(), term.GetDirection() == analyticsv1.SortDirection_SORT_DIRECTION_DESC,
		})
	}
	return sorted
}

func TestPartnershipIntensityListMapsFilterScopeAndSort(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		"partnership_intensity": {
			partnershipIntensityRow(901, "100", "200", 0.9),
			partnershipIntensityRow(902, "101", "201", 0.8),
			partnershipIntensityRow(903, "102", "202", 0.75),
			{"id": integerCell(904), "customer_bin": textCell("103")},
		},
	}}
	reads := newTablesClient(t, fake).PartnershipIntensityReads()

	pairs, total, err := listWithCount(t.Context(), reads, export.GetIndicatorFilter{
		Limit: 2, Offset: 2,
		// The API's default sort for this indicator.
		SortCriteria: []string{
			"CASE WHEN customer_bin IS NULL OR TRIM(customer_bin) = '' OR supplier_bin IS NULL OR TRIM(supplier_bin) = '' THEN 1 ELSE 0 END ASC NULLS LAST",
			"customer_percentage DESC NULLS LAST",
		},
		Regions:    region.Regions{region.FromInt32(4), region.FromInt32(7)},
		Years:      []int32{2025, 2024},
		SearchText: export.SortOption{Customer: " акимат ", SupplierBIN: "20", ID: " 90 "},
	})
	require.NoError(t, err)

	require.Len(t, fake.queries, 2, "the page, then the count")
	page, count := fake.queries[0], fake.queries[1]
	assert.True(t, count.GetWithTotal())
	assert.Zero(t, count.GetPage().GetLimit(), "a count asks for no rows")
	assert.False(t, page.GetWithTotal())
	assert.Equal(t, uint32(2), page.GetPage().GetLimit())
	assert.Equal(t, uint64(2), page.GetPage().GetOffset())
	assert.Equal(t, []partnershipIntensitySorted{{"missing_bins", false}, {"customer_percentage", true}, {"id", false}},
		partnershipIntensitySortedBy(page.GetOrderBy()), "pairs missing a BIN last, then the largest customer share")

	for _, request := range fake.queries {
		assert.Equal(t, "partnership_intensity", request.GetTable())
		assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
		assert.Empty(t, request.GetColumns())

		where := request.GetWhere()
		require.Len(t, where, 4)
		year := clause(t, where, "year").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, year.GetOp())
		assert.Equal(t, []int64{2025, 2024}, []int64{year.GetValues()[0].GetInteger(), year.GetValues()[1].GetInteger()})
		customer := clause(t, where, "customer_name").GetAnyOf()
		require.Len(t, customer, 2, "a customer is matched by BIN or by name")
		assert.Equal(t, "customer_bin", customer[0].GetColumn())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customer[0].GetOp())
		assert.Equal(t, analyticsv1.Operator_OPERATOR_CONTAINS, customer[1].GetOp())
		assert.Equal(t, "акимат", customer[1].GetValues()[0].GetText(), "the search text is trimmed")
		supplier := clause(t, where, "supplier_name").GetAnyOf()
		require.Len(t, supplier, 2)
		assert.Equal(t, "supplier_bin", supplier[0].GetColumn())
		assert.Equal(t, "20", supplier[0].GetValues()[0].GetText())
		id := clause(t, where, "id").GetAnyOf()
		require.Len(t, id, 1)
		assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, id[0].GetOp(), "a pair is found by the first digits of its identifier")
		assert.Equal(t, "90", id[0].GetValues()[0].GetText())
		assert.Empty(t, clausesOn(where, "region_id"), "regions travel in the scope only")
		assert.Empty(t, clausesOn(where, "missing_bins"), "missing BINs order the list, they do not filter it")
	}

	assert.Equal(t, int64(4), total)
	require.Len(t, pairs, 2)
	pair := pairs[0]
	assert.Equal(t, int64(903), pair.ID)
	assert.Equal(t, "102", pair.CustomerBIN)
	assert.Equal(t, "202", pair.SupplierBIN)
	assert.Equal(t, 12, pair.Count)
	assert.InDelta(t, 0.75, pair.CustomerPercentage, 0, "the service converts shares to percent")
	assert.InDelta(t, 0.25, pair.SupplierPercentage, 0)
	assert.Equal(t, int32(2025), pair.Year)
	assert.Equal(t, int32(4), pair.RegionID)
	assert.Empty(t, pair.Customer.BIN, "companies are attached by the service")

	incomplete := pairs[1]
	assert.Equal(t, int64(904), incomplete.ID)
	assert.Equal(t, "103", incomplete.CustomerBIN)
	assert.Empty(t, incomplete.SupplierBIN)
	assert.Zero(t, incomplete.Count)
	assert.Zero(t, incomplete.CustomerPercentage)
	assert.Zero(t, incomplete.Year)
	assert.Zero(t, incomplete.RegionID)
}

func TestPartnershipIntensityListDefaults(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		"partnership_intensity": {partnershipIntensityRow(901, "100", "200", 0.9)},
	}}
	reads := newTablesClient(t, fake).PartnershipIntensityReads()

	pairs, total, err := listWithCount(t.Context(), reads, export.GetIndicatorFilter{
		Years: []int32{2025}, SortCriteria: []string{"csp.count ASC NULLS LAST"},
	})
	require.NoError(t, err)

	assert.Len(t, pairs, 1)
	assert.Equal(t, int64(1), total)
	require.Len(t, fake.queries, 2)
	request := fake.queries[0]
	assert.True(t, request.GetScope().GetAllRegions())
	assert.Equal(t, uint32(20), request.GetPage().GetLimit(), "the default page")
	require.Len(t, request.GetWhere(), 1)
	assert.Equal(t, int64(2025), clause(t, request.GetWhere(), "year").GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Equal(t, []partnershipIntensitySorted{{"count", false}, {"customer_percentage", true}, {"id", false}},
		partnershipIntensitySortedBy(request.GetOrderBy()))
}

func TestPartnershipIntensityOrder(t *testing.T) {
	t.Parallel()

	type sorted = partnershipIntensitySorted
	byShare := []sorted{{"customer_percentage", true}, {"id", false}}
	then := func(first sorted) []sorted { return append([]sorted{first}, byShare...) }
	tests := []struct {
		name     string
		criteria []string
		want     []sorted
	}{
		{"no criteria", nil, byShare},
		{"missing BINs last", []string{"CASE WHEN customer_bin IS NULL THEN 1 ELSE 0 END ASC"}, then(sorted{"missing_bins", false})},
		{"missing BINs descending is the default order", []string{"CASE WHEN customer_bin IS NULL THEN 1 ELSE 0 END DESC"}, byShare},
		{"customer share ascending", []string{"customer_percentage ASC"}, []sorted{{"customer_percentage", false}, {"id", false}}},
		{"supplier share", []string{"supplier_percentage DESC NULLS LAST"}, then(sorted{"supplier_percentage", true})},
		{"contract count", []string{"contract_count DESC"}, then(sorted{"count", true})},
		{"customer BIN", []string{"customer_bin ASC"}, then(sorted{"customer_bin", false})},
		{"supplier BIN", []string{"supplier_bin DESC"}, then(sorted{"supplier_bin", true})},
		{"region", []string{"region_id ASC"}, then(sorted{"region_id", false})},
		{"year", []string{"year DESC"}, then(sorted{"year", true})},
		{"identifier descending", []string{"csp.id DESC"}, []sorted{{"id", true}}},
		{"identifier ascending", []string{"id ASC"}, []sorted{{"id", false}}},
		{"unknown field", []string{"name ASC"}, byShare},
		{"only the first criterion counts", []string{"year ASC", "count DESC"}, then(sorted{"year", false})},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.want, partnershipIntensitySortedBy(partnershipIntensityOrder(test.criteria)))
		})
	}
}

func TestPartnershipIntensityFetchAllReadsTheWholeExportStream(t *testing.T) {
	t.Parallel()
	fake := &tablesFake{tables: map[string]tableRows{
		"partnership_intensity": {
			partnershipIntensityRow(901, "100", "200", 0.9), partnershipIntensityRow(902, "101", "201", 0.8),
		},
	}}
	reads := newTablesClient(t, fake).PartnershipIntensityReads()

	filter := export.GetIndicatorFilter{
		IsFetchAll: true, Years: []int32{2024}, Regions: region.Regions{region.FromInt32(5)},
		SortCriteria: []string{"CASE WHEN customer_bin IS NULL THEN 1 ELSE 0 END ASC"},
	}
	pairs, err := reads.List(t.Context(), filter)
	require.NoError(t, err)

	assert.Empty(t, fake.queries)
	require.Len(t, fake.exports, 1)
	request := fake.exports[0]
	assert.Equal(t, "partnership_intensity", request.GetTable())
	assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
	require.Len(t, request.GetWhere(), 1)
	assert.Equal(t, int64(2024), clause(t, request.GetWhere(), "year").GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Equal(t, []partnershipIntensitySorted{{"missing_bins", false}, {"customer_percentage", true}, {"id", false}},
		partnershipIntensitySortedBy(request.GetOrderBy()))
	require.Len(t, pairs, 2)
	assert.Equal(t, int64(902), pairs[1].ID)
	assert.Equal(t, "101", pairs[1].CustomerBIN)

	total, err := reads.Count(t.Context(), filter)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total, "every matching pair was read")
}

func TestPartnershipIntensityExportBatchContinuesAfterAnIdentifier(t *testing.T) {
	t.Parallel()
	rows := make(tableRows, 0, 1500)
	for id := range int64(1500) {
		rows = append(rows, partnershipIntensityRow(id+101, "100", "200", 0.5))
	}
	fake := &tablesFake{tables: map[string]tableRows{"partnership_intensity": rows}}
	reads := newTablesClient(t, fake).PartnershipIntensityReads()
	filter := export.GetIndicatorFilter{
		Regions: region.Regions{region.FromInt32(5)}, Years: []int32{2025}, SortCriteria: []string{"count DESC"},
	}

	batch, err := reads.ListExportBatch(t.Context(), filter, 100, 4000)
	require.NoError(t, err)

	require.Len(t, fake.queries, 2, "a batch larger than an analytics service page is read in pages")
	for position, request := range fake.queries {
		assert.Equal(t, "partnership_intensity", request.GetTable())
		assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
		assert.Equal(t, []partnershipIntensitySorted{{"id", false}}, partnershipIntensitySortedBy(request.GetOrderBy()),
			"identifier order is asked for: the table's key is not the identifier")
		assert.False(t, request.GetWithTotal())
		assert.Equal(t, uint32(1000), request.GetPage().GetLimit())
		assert.Equal(t, uint64(1000*position), request.GetPage().GetOffset())
		where := request.GetWhere()
		require.Len(t, where, 2)
		assert.Equal(t, int64(2025), clause(t, where, "year").GetAnyOf()[0].GetValues()[0].GetInteger())
		after := clause(t, where, "id").GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, after.GetOp())
		assert.Equal(t, int64(100), after.GetValues()[0].GetInteger())
	}
	require.Len(t, batch, 1500)
	assert.Equal(t, int64(101), batch[0].ID)
	assert.Equal(t, int64(1600), batch[1499].ID, "the identifier the next batch continues after")
	assert.InDelta(t, 50, batch[0].CustomerPercentage, 0, "export batches carry percent, as in PostgreSQL")
	assert.InDelta(t, 25, batch[0].SupplierPercentage, 0)
	assert.Equal(t, "100", batch[0].CustomerBIN)
	assert.Equal(t, "200", batch[0].SupplierBIN)
	assert.Equal(t, 12, batch[0].Count)
	assert.Equal(t, int32(2025), batch[0].Year)
	assert.Equal(t, int32(4), batch[0].RegionID)

	// A search by identifier narrows a batch like any other condition.
	fake.queries = nil
	_, err = reads.ListExportBatch(t.Context(), export.GetIndicatorFilter{SearchText: export.SortOption{ID: "15"}}, 0, 10)
	require.NoError(t, err)
	require.Len(t, fake.queries, 1)
	assert.Equal(t, uint32(10), fake.queries[0].GetPage().GetLimit())
	ids := clausesOn(fake.queries[0].GetWhere(), "id")
	require.Len(t, ids, 2)
	assert.Equal(t, analyticsv1.Operator_OPERATOR_STARTS_WITH, ids[0].GetAnyOf()[0].GetOp())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, ids[1].GetAnyOf()[0].GetOp())
}

func TestPartnershipIntensityYearsAndLastUpdate(t *testing.T) {
	t.Parallel()
	publishedAt := time.Date(2026, 10, 13, 18, 30, 0, 0, time.UTC)
	fake := &tablesFake{tables: map[string]tableRows{
		"partnership_intensity": {{"year": integerCell(2025)}, {"year": integerCell(2024)}},
	}}
	reads := newTablesClient(t, fake).PartnershipIntensityReads()

	years, err := reads.AvailableYears(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int32{2025, 2024}, years)
	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "partnership_intensity", request.GetTable())
	assert.True(t, request.GetDistinct())
	assert.Equal(t, []string{"year"}, request.GetColumns())
	assert.True(t, request.GetScope().GetAllRegions(), "which years exist does not depend on the user")
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())

	lastUpdatedAt, err := reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	assert.Nil(t, lastUpdatedAt, "nothing published yet")

	fake.publishedAt = timestamppb.New(publishedAt)
	lastUpdatedAt, err = reads.LastUpdatedAt(t.Context())
	require.NoError(t, err)
	require.NotNil(t, lastUpdatedAt)
	assert.True(t, publishedAt.Equal(*lastUpdatedAt))
}

func TestPartnershipIntensityContractsOfAPair(t *testing.T) {
	t.Parallel()
	timeCell := func(at time.Time) *analyticsv1.Cell {
		return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(at)}}
	}
	fake := &tablesFake{tables: map[string]tableRows{
		"partnership_intensity_contracts": {
			{
				"customer_bin": textCell("100"), "supplier_bin": textCell("200"), "year": integerCell(2025),
				"id": integerCell(9), "counted": {Kind: &analyticsv1.Cell_Flag{Flag: true}},
				"contract_sum": numberCell(1500.5), "fakt_sum": numberCell(1400.25),
				"root_id": integerCell(9), "parent_id": integerCell(0),
				// 20:00 UTC on 30 June is already 1 July in Kazakhstan.
				"crdate":           timeCell(time.Date(2025, 6, 30, 20, 0, 0, 0, time.UTC)),
				"last_update_date": timeCell(time.Date(2025, 8, 2, 6, 0, 0, 0, time.UTC)),
				"fakt_trade_name":  textCell("Аукцион"), "region_id": integerCell(4),
			},
			{"id": integerCell(8)},
			{"id": integerCell(7)},
		},
	}}
	reads := newTablesClient(t, fake).PartnershipIntensityReads()

	contracts, total, err := reads.GetPartnershipContracts(t.Context(), "100", "200", 2025, []int32{4, 7}, 2, 0)
	require.NoError(t, err)

	require.Len(t, fake.queries, 1, "one query returns both the page and the total")
	request := fake.queries[0]
	assert.Equal(t, "partnership_intensity_contracts", request.GetTable())
	assert.Equal(t, []int32{4, 7}, request.GetScope().GetAllowed().GetRegionIds())
	assert.True(t, request.GetWithTotal())
	assert.Equal(t, uint32(2), request.GetPage().GetLimit())
	assert.Zero(t, request.GetPage().GetOffset())
	where := request.GetWhere()
	require.Len(t, where, 3, "every original contract of the pair is listed, counted or not")
	for column, want := range map[string]string{"customer_bin": "100", "supplier_bin": "200"} {
		condition := clause(t, where, column).GetAnyOf()[0]
		assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, condition.GetOp())
		assert.Equal(t, want, condition.GetValues()[0].GetText())
	}
	year := clause(t, where, "year").GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_IN, year.GetOp())
	assert.Equal(t, int64(2025), year.GetValues()[0].GetInteger())
	require.Len(t, request.GetOrderBy(), 2, "newest first, the larger identifier first on the same instant")
	assert.Equal(t, "crdate", request.GetOrderBy()[0].GetColumn())
	assert.Equal(t, "id", request.GetOrderBy()[1].GetColumn())
	for _, term := range request.GetOrderBy() {
		assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, term.GetDirection())
	}

	assert.Equal(t, int64(3), total)
	require.Len(t, contracts, 2)
	first := contracts[0]
	assert.Equal(t, int64(9), first.ID)
	assert.InDelta(t, 1500.5, first.ContractSum, 0)
	assert.InDelta(t, 1400.25, first.FaktSum, 0)
	assert.Equal(t, int64(9), first.RootID)
	assert.Zero(t, first.ParentID)
	assert.Equal(t, "100", first.CustomerBIN)
	assert.Equal(t, "200", first.SupplierBIN)
	assert.Equal(t, "2025-07-01", first.CrDate)
	assert.Equal(t, "2025-08-02", first.LastUpdateDate)
	assert.Equal(t, 2025, first.FinYear)
	assert.Equal(t, "Аукцион", first.FaktTradeName)
	assert.Empty(t, contracts[1].CrDate, "a contract without a creation date has no date text")
	assert.Empty(t, contracts[1].LastUpdateDate)

	// A user without assigned regions reads every region.
	_, _, err = reads.GetPartnershipContracts(t.Context(), "100", "200", 2025, nil, 20, 40)
	require.NoError(t, err)
	require.Len(t, fake.queries, 2)
	assert.True(t, fake.queries[1].GetScope().GetAllRegions())
	assert.Equal(t, uint64(40), fake.queries[1].GetPage().GetOffset())
	assert.True(t, fake.queries[1].GetWithTotal())
}
