package query_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
)

// Companies with counts per set of regions: a row is the signals whose
// regions are exactly that set, so a signal is in one row only.
var regionSetTable = module.Table{
	Name:    "region_sets",
	Regions: "region_ids",
	Key:     []string{"company", "region_ids"},
	Columns: []module.Column{
		{Name: "company", Kind: module.Text},
		{Name: "region_ids", Kind: module.Integers},
		{Name: "a", Kind: module.Integer},
		{Name: "b", Kind: module.Integer},
		{Name: "score", Kind: module.Integer},
		{Name: "share", Kind: module.Number},
	},
}

// One row per company, keyed by it.
var perCompanyTable = module.Table{
	Name: "per_company",
	Key:  []string{"company"},
	Columns: []module.Column{
		{Name: "company", Kind: module.Text},
		{Name: "a", Kind: module.Integer},
		{Name: "b", Kind: module.Integer},
	},
}

func aggregateFixtures(t *testing.T) (*chdb.DB, string) {
	t.Helper()
	ctx := context.Background()
	db := chtest.Open(t)
	const buildID = "t"
	statements := []string{
		"CREATE DATABASE ${build}",
		`CREATE TABLE ${build}.region_sets (
			company String, region_ids Array(UInt16), a Int64, b Int64, score Int64, share Float64
		) ENGINE = MergeTree ORDER BY (company, region_ids)`,
		`INSERT INTO ${build}.region_sets VALUES
			('x', [1], 2, 0, 30, 0.5),
			('x', [2], 1, 1, 90, 0.25),
			('x', [1, 2], 0, 4, 0, 0),
			('y', [2], 5, 0, 10, 1),
			('z', [3], 1, 0, 0, 0)`,
		`CREATE TABLE ${build}.per_company (company String, a Int64, b Int64) ENGINE = MergeTree ORDER BY company`,
		`INSERT INTO ${build}.per_company VALUES ('x', 3, 5), ('y', 5, 0), ('z', 1, 0), ('w', 0, 0)`,
	}
	for _, statement := range statements {
		require.NoError(t, db.Exec(ctx, db.Render(statement, buildID)), statement)
	}
	return db, buildID
}

func TestAggregateCombinesTheRowsOfACallersRegions(t *testing.T) {
	t.Parallel()
	db, buildID := aggregateFixtures(t)
	reader := query.NewReader(db)
	total := query.Measure{Name: "total", Function: query.Sum, Columns: []string{"a", "b"}}

	tests := []struct {
		name  string
		scope query.Scope
		want  [][]any
		count uint64
	}{
		// x: [1] and [1,2] are visible; the signal of both regions counts once.
		{"one region", query.Scope{Regions: []int32{1}}, [][]any{{"x", int64(6)}}, 1},
		{"two regions", query.Scope{Regions: []int32{1, 2}}, [][]any{{"x", int64(8)}, {"y", int64(5)}}, 2},
		{"every region", query.Scope{AllRegions: true}, [][]any{{"x", int64(8)}, {"y", int64(5)}, {"z", int64(1)}}, 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			result, err := reader.Aggregate(context.Background(), buildID, regionSetTable, query.AggregateRequest{
				Scope:     test.scope,
				GroupBy:   []string{"company"},
				Measures:  []query.Measure{total},
				OrderBy:   []query.Order{{Column: "total", Descending: true}},
				Limit:     10,
				WithTotal: true,
			})
			require.NoError(t, err)
			assert.Equal(t, []string{"company", "total"}, result.Columns)
			assert.Equal(t, test.want, result.Rows)
			assert.Equal(t, test.count, result.Total)
		})
	}
}

func TestAggregateFiltersAndSortsOnMeasuresAndFormulas(t *testing.T) {
	t.Parallel()
	db, buildID := aggregateFixtures(t)
	reader := query.NewReader(db)

	measure := func(name string) *query.Expression { return &query.Expression{Measure: name} }
	constant := func(value int64) *query.Expression { return &query.Expression{Integer: value} }
	// The integer mean of score per counted row, which is zero for a
	// company with no counted rows instead of a division error.
	mean := query.Formula{Name: "mean", Expression: query.Expression{
		Operator: query.Divide,
		Left:     measure("score_sum"),
		Right:    &query.Expression{Operator: query.Multiply, Left: measure("rows"), Right: constant(1)},
	}}
	result, err := reader.Aggregate(context.Background(), buildID, regionSetTable, query.AggregateRequest{
		Scope:   query.Scope{AllRegions: true},
		GroupBy: []string{"company"},
		Measures: []query.Measure{
			{Name: "score_sum", Function: query.Sum, Columns: []string{"score"}},
			{Name: "score_max", Function: query.Max, Columns: []string{"score"}},
			{Name: "rows", Function: query.CountDistinct, Columns: []string{"a", "b"}},
			{Name: "shares", Function: query.Sum, Columns: []string{"share"}},
		},
		Formulas: []query.Formula{mean},
		Having:   []query.Clause{{{Column: "score_max", Op: query.Greater, Values: []any{int64(0)}}}},
		OrderBy:  []query.Order{{Column: "mean", Descending: true}},
		Limit:    10,
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"company", "score_sum", "score_max", "rows", "shares", "mean"}, result.Columns)
	assert.Equal(t, [][]any{
		{"x", int64(120), int64(90), int64(3), 0.75, int64(40)},
		{"y", int64(10), int64(10), int64(1), 1.0, int64(10)},
	}, result.Rows)
}

// Grouping by the key of a table computes each measure on its one row; the
// result is the same as grouping.
func TestAggregateByTheTableKeyReadsRowsAsGroups(t *testing.T) {
	t.Parallel()
	db, buildID := aggregateFixtures(t)
	result, err := query.NewReader(db).Aggregate(context.Background(), buildID, perCompanyTable, query.AggregateRequest{
		Scope:     query.Scope{AllRegions: true},
		GroupBy:   []string{"company"},
		Measures:  []query.Measure{{Name: "visible", Function: query.Sum, Columns: []string{"b"}}},
		Having:    []query.Clause{{{Column: "visible", Op: query.GreaterOrEqual, Values: []any{int64(0)}}}},
		OrderBy:   []query.Order{{Column: "visible", Descending: true}},
		Limit:     2,
		Offset:    1,
		WithTotal: true,
	})
	require.NoError(t, err)
	assert.Equal(t, [][]any{{"w", int64(0)}, {"y", int64(0)}}, result.Rows)
	assert.Equal(t, uint64(4), result.Total)
}

func TestAggregateRejectsWhatItCannotCompileSafely(t *testing.T) {
	t.Parallel()
	db, buildID := aggregateFixtures(t)
	reader := query.NewReader(db)
	valid := func() query.AggregateRequest {
		return query.AggregateRequest{
			Scope:    query.Scope{Regions: []int32{1}},
			GroupBy:  []string{"company"},
			Measures: []query.Measure{{Name: "total", Function: query.Sum, Columns: []string{"a"}}},
			Limit:    10,
		}
	}
	tests := []struct {
		name   string
		change func(*query.AggregateRequest)
		want   error
	}{
		{"no scope", func(r *query.AggregateRequest) { r.Scope = query.Scope{} }, query.ErrInvalid},
		{"no grouped column", func(r *query.AggregateRequest) { r.GroupBy = nil }, query.ErrInvalid},
		{"group by a list", func(r *query.AggregateRequest) { r.GroupBy = []string{"region_ids"} }, query.ErrInvalid},
		{"undeclared column", func(r *query.AggregateRequest) { r.Measures[0].Columns = []string{"secret"} }, query.ErrInvalid},
		{"sum of text", func(r *query.AggregateRequest) { r.Measures[0].Columns = []string{"company"} }, query.ErrInvalid},
		{"name of a column", func(r *query.AggregateRequest) { r.Measures[0].Name = "a" }, query.ErrInvalid},
		{"name that is not an identifier", func(r *query.AggregateRequest) { r.Measures[0].Name = "x) --" }, query.ErrInvalid},
		{"text compared with a count", func(r *query.AggregateRequest) {
			r.Having = []query.Clause{{{Column: "total", Op: query.Contains, Values: []any{"1"}}}}
		}, query.ErrInvalid},
		{"condition on an unknown measure", func(r *query.AggregateRequest) {
			r.Having = []query.Clause{{{Column: "a", Op: query.Greater, Values: []any{int64(1)}}}}
		}, query.ErrInvalid},
		{"sort by a column not grouped", func(r *query.AggregateRequest) { r.OrderBy = []query.Order{{Column: "a"}} }, query.ErrInvalid},
		{"formula on an unknown measure", func(r *query.AggregateRequest) {
			r.Formulas = []query.Formula{{Name: "f", Expression: query.Expression{Measure: "nope"}}}
		}, query.ErrInvalid},
		{"operator with one operand", func(r *query.AggregateRequest) {
			r.Formulas = []query.Formula{{Name: "f", Expression: query.Expression{Operator: query.Add, Left: &query.Expression{Integer: 1}}}}
		}, query.ErrInvalid},
		{"page above the limit", func(r *query.AggregateRequest) { r.Limit = query.MaxPageSize + 1 }, query.ErrInvalid},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			request := valid()
			test.change(&request)
			_, err := reader.Aggregate(context.Background(), buildID, regionSetTable, request)
			assert.True(t, errors.Is(err, test.want), "got %v", err)
		})
	}

	// A table without regions still needs an all-regions scope.
	_, err := reader.Aggregate(context.Background(), buildID, perCompanyTable, valid())
	require.ErrorIs(t, err, query.ErrScope)
}
