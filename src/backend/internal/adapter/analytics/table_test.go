package analytics

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// listWithCount reads a page and its count the way the service does.
func listWithCount[T any](
	ctx context.Context,
	reads interface {
		List(context.Context, export.GetIndicatorFilter) ([]T, error)
		Count(context.Context, export.GetIndicatorFilter) (int64, error)
	},
	filter export.GetIndicatorFilter,
) ([]T, int64, error) {
	rows, err := reads.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	total, err := reads.Count(ctx, filter)
	return rows, total, err
}

func testTable(client *Client, spec tableSpec[int64]) *Table[int64] {
	spec.name = "table"
	spec.row = func(row record) int64 { return row.integer("id") }
	spec.clauses = func(export.GetIndicatorFilter) []*analyticsv1.Clause { return nil }
	if spec.sort == nil {
		spec.sort = sortedBy(map[string]string{"id": "id"})
	}
	return newTable(client, spec)
}

func TestTableListKeepsTheDeclaredOrderAndPage(t *testing.T) {
	t.Parallel()
	fallback := order("total", true)
	tests := []struct {
		name      string
		spec      tableSpec[int64]
		filter    export.GetIndicatorFilter
		wantOrder []string
		wantLimit uint32
	}{
		{name: "key order without a sort", filter: export.GetIndicatorFilter{Limit: 5}, wantLimit: 5},
		{
			name:      "a criterion the table can sort by",
			filter:    export.GetIndicatorFilter{Limit: 5, SortCriteria: []string{"id DESC NULLS LAST"}},
			wantOrder: []string{"id"},
			wantLimit: 5,
		},
		{
			name:      "the fallback of a table with a default order",
			spec:      tableSpec[int64]{sort: sortedBy(map[string]string{"id": "id"}, fallback)},
			filter:    export.GetIndicatorFilter{Limit: 5, SortCriteria: []string{"other ASC"}},
			wantOrder: []string{"total"},
			wantLimit: 5,
		},
		{name: "the default page of a table that has one", spec: tableSpec[int64]{defaultLimit: 20}, wantLimit: 20},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeAnalytics{columns: []string{"id"}, rows: []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(1)}}}}
			table := testTable(newTestClient(t, fake), test.spec)

			rows, err := table.List(t.Context(), test.filter)
			require.NoError(t, err)

			assert.Equal(t, []int64{1}, rows)
			require.Len(t, fake.queries, 1)
			var columns []string
			for _, orderBy := range fake.queries[0].GetOrderBy() {
				columns = append(columns, orderBy.GetColumn())
			}
			assert.Equal(t, test.wantOrder, columns)
			assert.Equal(t, test.wantLimit, fake.queries[0].GetPage().GetLimit())
		})
	}
}

func TestTableWithoutALimitOrDefaultReadsNothing(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	table := testTable(newTestClient(t, fake), tableSpec[int64]{})

	rows, err := table.List(t.Context(), export.GetIndicatorFilter{})

	require.NoError(t, err)
	assert.Empty(t, rows)
	assert.NotNil(t, rows)
	assert.Empty(t, fake.queries)
}

func TestTableFetchAllUsesTheDeclaredExportOrder(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	table := testTable(newTestClient(t, fake), tableSpec[int64]{
		exportSort: func([]string) []*analyticsv1.Order { return []*analyticsv1.Order{order("share", true)} },
	})

	rows, err := table.List(t.Context(), export.GetIndicatorFilter{IsFetchAll: true})

	require.NoError(t, err)
	assert.Empty(t, rows)
	assert.NotNil(t, rows, "an empty list is a list")
	require.Len(t, fake.exportRequest.GetOrderBy(), 1)
	assert.Equal(t, "share", fake.exportRequest.GetOrderBy()[0].GetColumn())
}

func TestTableExportBatchFollowsTheDeclaredCursor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		spec       tableSpec[int64]
		wantColumn string
		wantOrder  bool
	}{
		{name: "the identifier in key order", wantColumn: "id"},
		{name: "another cursor column", spec: tableSpec[int64]{cursor: "last_id"}, wantColumn: "last_id"},
		{name: "a cursor that is not the key", spec: tableSpec[int64]{cursorIsNotKey: true}, wantColumn: "id", wantOrder: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeAnalytics{}
			table := testTable(newTestClient(t, fake), test.spec)

			_, err := table.ListExportBatch(t.Context(), export.GetIndicatorFilter{
				Regions: region.Regions{region.FromInt32(5)}, SortCriteria: []string{"id DESC"},
			}, 10, 500)
			require.NoError(t, err)

			require.Len(t, fake.queries, 1)
			request := fake.queries[0]
			assert.Equal(t, []int32{5}, request.GetScope().GetAllowed().GetRegionIds())
			after := clause(t, request.GetWhere(), test.wantColumn).GetAnyOf()[0]
			assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, after.GetOp())
			assert.Equal(t, int64(10), after.GetValues()[0].GetInteger())
			if test.wantOrder {
				require.Len(t, request.GetOrderBy(), 1)
				assert.Equal(t, test.wantColumn, request.GetOrderBy()[0].GetColumn())
				assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_ASC, request.GetOrderBy()[0].GetDirection())
			} else {
				assert.Empty(t, request.GetOrderBy(), "the filter's sort does not apply to a batch")
			}
		})
	}
}

func TestTableWithoutATradeMethodColumnOffersNone(t *testing.T) {
	t.Parallel()
	fake := &fakeAnalytics{}
	table := testTable(newTestClient(t, fake), tableSpec[int64]{})

	methods, err := table.AvailableTradeMethods(t.Context())

	require.NoError(t, err)
	assert.Empty(t, methods)
	assert.NotNil(t, methods)
	assert.Empty(t, fake.queries, "the table has no such column to ask for")
}

// Every indicator read through a table asks the same three things of its own
// table. The fragmentation methods are the indicator's definition, not a read.
func TestIndicatorTablesServeTheirFilterValuesAndFreshness(t *testing.T) {
	t.Parallel()
	type shared interface {
		AvailableYears(context.Context) ([]int32, error)
		AvailableTradeMethods(context.Context) ([]string, error)
		LastUpdatedAt(context.Context) (*time.Time, error)
	}
	publishedAt := time.Date(2026, 10, 13, 18, 30, 0, 0, time.UTC)
	tests := []struct {
		name        string
		table       string
		reads       func(*Client) shared
		wantMethods []string
		noMethods   bool
	}{
		{name: "minimal dumping", table: "minimal_dumping", reads: func(c *Client) shared { return c.MinimalDumpingReads() }},
		{name: "super dumping", table: "super_dumping", reads: func(c *Client) shared { return c.SuperDumpingReads() }},
		{name: "accelerated payments", table: "accelerated_payments", reads: func(c *Client) shared { return c.AcceleratedPaymentsReads() }},
		{name: "contract sum increase", table: "contract_sum_increase", reads: func(c *Client) shared { return c.ContractSumIncreaseReads() }},
		{name: "partnership intensity", table: "partnership_intensity", reads: func(c *Client) shared { return c.PartnershipIntensityReads() }, noMethods: true},
		{
			name: "contract fragmentation", table: "contract_fragmentation",
			reads:       func(c *Client) shared { return c.ContractFragmentationReads() },
			wantMethods: indicator.DirectAwardTradeMethods(), noMethods: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeAnalytics{
				columns: []string{"year"},
				rows:    []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{integerCell(2025)}}, {Cells: []*analyticsv1.Cell{integerCell(2024)}}},
			}
			reads := test.reads(newTestClient(t, fake))

			years, err := reads.AvailableYears(t.Context())
			require.NoError(t, err)
			assert.Equal(t, []int32{2025, 2024}, years)
			request := fake.queries[0]
			assert.Equal(t, test.table, request.GetTable())
			assert.True(t, request.GetDistinct())
			assert.True(t, request.GetScope().GetAllRegions(), "filter values describe what exists, not what a user sees")
			assert.Equal(t, []string{"year"}, request.GetColumns())
			assert.Equal(t, "year", request.GetOrderBy()[0].GetColumn())
			assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())

			fake.columns = []string{"fakt_trade_name"}
			fake.rows = []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{textCell("")}}, {Cells: []*analyticsv1.Cell{textCell("Аукцион")}}}
			methods, err := reads.AvailableTradeMethods(t.Context())
			require.NoError(t, err)
			if test.noMethods {
				assert.Len(t, fake.queries, 1, "no read of a column the indicator does not filter by")
				if test.wantMethods == nil {
					assert.Empty(t, methods)
				} else {
					assert.Equal(t, test.wantMethods, methods)
				}
			} else {
				assert.Equal(t, []string{"Аукцион"}, methods, "an empty name is not a filter value")
				assert.Equal(t, test.table, fake.queries[1].GetTable())
				assert.True(t, fake.queries[1].GetDistinct())
				assert.Equal(t, []string{"fakt_trade_name"}, fake.queries[1].GetColumns())
				assert.True(t, fake.queries[1].GetScope().GetAllRegions())
				assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_ASC, fake.queries[1].GetOrderBy()[0].GetDirection())
			}

			lastUpdatedAt, err := reads.LastUpdatedAt(t.Context())
			require.NoError(t, err)
			assert.Nil(t, lastUpdatedAt, "nothing published yet")

			fake.publishedAt = timestamppb.New(publishedAt)
			lastUpdatedAt, err = reads.LastUpdatedAt(t.Context())
			require.NoError(t, err)
			require.NotNil(t, lastUpdatedAt)
			assert.True(t, publishedAt.Equal(*lastUpdatedAt))
		})
	}
}

func TestReadsBeforeTheFirstBuildAreNamedAndValuesAreEmpty(t *testing.T) {
	t.Parallel()
	client := newTableClient(t, &tableFake{
		failure: connect.NewError(connect.CodeFailedPrecondition, errors.New("no build has been published")),
	})

	count, err := client.SuperDumpingReads().Count(t.Context(), export.GetIndicatorFilter{})
	require.ErrorIs(t, err, apperror.ErrAnalyticsNotBuilt, "a count of zero would be false")
	assert.Zero(t, count)

	years, err := client.SuperDumpingReads().AvailableYears(t.Context())
	require.NoError(t, err, "no year exists yet")
	assert.Empty(t, years)
}

// An export of a whole list used to page it: every 1,000 rows was a query
// that sorted the list again, and every 4,000 also counted it. Stream reads
// it in one export, in the list's order, and hands it on in batches.
func TestStreamReadsAWholeListInOneExport(t *testing.T) {
	t.Parallel()
	const total, batch = 10_000, 4_000
	rows := make(tableRows, 0, total)
	for id := range int64(total) {
		rows = append(rows, map[string]*analyticsv1.Cell{"id": integerCell(id + 1)})
	}
	fake := &tablesFake{tables: map[string]tableRows{"items": rows}}
	completed := 0
	table := newTable(newTablesClient(t, fake), tableSpec[int64]{
		name:    "items",
		row:     func(row record) int64 { return row.integer("id") },
		clauses: func(export.GetIndicatorFilter) []*analyticsv1.Clause { return nil },
		sort: func([]string) []*analyticsv1.Order {
			return []*analyticsv1.Order{order("id", true)}
		},
		complete: func(context.Context, *Client, []int64) error {
			completed++
			return nil
		},
	})
	filter := export.GetIndicatorFilter{Regions: region.Regions{region.Astana}, ForWorkbook: true}

	// The former export: a window of a batch at a time with its count.
	paged := 0
	for offset := int32(0); ; offset += batch {
		page := filter
		page.Offset, page.Limit = offset, batch
		items, _, err := listWithCount[int64](t.Context(), table, page)
		require.NoError(t, err)
		paged += len(items)
		if len(items) == 0 {
			break
		}
	}
	require.Equal(t, total, paged)
	pagedReads := len(fake.queries)
	fake.queries, completed = nil, 0

	var sizes []int
	var ids []int64
	err := table.Stream(t.Context(), filter, batch, func(items []int64) error {
		sizes = append(sizes, len(items))
		ids = append(ids, items...)
		return nil
	})
	require.NoError(t, err)
	t.Logf("paged reads: %d queries; streamed reads: %d queries, %d export", pagedReads, len(fake.queries), len(fake.exports))
	assert.Greater(t, pagedReads, 10)
	assert.Empty(t, fake.queries, "no page and no count")
	require.Len(t, fake.exports, 1)
	assert.Equal(t, "id", fake.exports[0].GetOrderBy()[0].GetColumn(), "the list's order")
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, fake.exports[0].GetOrderBy()[0].GetDirection())
	assert.Equal(t, []int{4_000, 4_000, 2_000}, sizes)
	assert.Equal(t, 3, completed, "every batch is completed for the workbook")
	assert.Len(t, ids, total)
}
