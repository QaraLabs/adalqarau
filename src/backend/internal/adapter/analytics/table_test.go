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
