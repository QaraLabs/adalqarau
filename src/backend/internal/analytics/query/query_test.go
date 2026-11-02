package query_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
)

var signalColumns = []module.Column{
	{Name: "id", Kind: module.Integer},
	{Name: "region_ids", Kind: module.Integers},
	{Name: "tender_numbers", Kind: module.Texts},
	{Name: "contract_ids", Kind: module.Integers},
}

// signals builds a table of rows that span regions and carry lists.
func signals(t *testing.T) (*chdb.DB, string) {
	t.Helper()
	ctx := context.Background()
	db := chtest.Open(t)
	const buildID = "t"
	statements := []string{
		"CREATE DATABASE ${build}",
		`CREATE TABLE ${build}.signals (
			id Int64, region_ids Array(UInt16), tender_numbers Array(String), contract_ids Array(Int64)
		) ENGINE = MergeTree ORDER BY id`,
		`INSERT INTO ${build}.signals VALUES
			(1, [1], ['АБВ-100', 'xyz'], [5001, 5002]),
			(2, [2, 3], ['где-200'], [6001]),
			(3, [], [], [])`,
	}
	for _, statement := range statements {
		if err := db.Exec(ctx, db.Render(statement, buildID)); err != nil {
			t.Fatalf("prepare: %v", err)
		}
	}
	return db, buildID
}

func queryIDs(t *testing.T, db *chdb.DB, buildID string, table module.Table, request query.Request) ([]int64, error) {
	t.Helper()
	request.Limit = 100
	result, err := query.NewReader(db).Query(context.Background(), buildID, table, request)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, row := range result.Rows {
		id, ok := row[0].(int64)
		if !ok {
			t.Fatalf("id cell is %T", row[0])
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// Every column is selected through a cast under its own name. A keyset page
// must still use the primary key: scanning instead makes paging through a table
// quadratic, which at production size is hours instead of minutes.
func TestKeysetPageReadsFromTheCursorNotTheWholeTable(t *testing.T) {
	ctx := context.Background()
	db := chtest.Open(t)
	const buildID = "t"
	for _, statement := range []string{
		"CREATE DATABASE ${build}",
		`CREATE TABLE ${build}.pages (id Int64, region_id UInt16) ENGINE = MergeTree ORDER BY id
		AS SELECT toInt64(number + 1), toUInt16(number % 20) FROM numbers(500000)`,
	} {
		if err := db.Exec(ctx, db.Render(statement, buildID)); err != nil {
			t.Fatalf("prepare: %v", err)
		}
	}
	table := module.Table{
		Name: "pages", Region: "region_id", Key: []string{"id"},
		Columns: []module.Column{{Name: "id", Kind: module.Integer}, {Name: "region_id", Kind: module.Integer}},
	}
	// Fails the query if it reads the table: the two regions are a tenth of the
	// rows, so a hundred of them need a few thousand from the cursor on.
	bounded := clickhouse.Context(ctx, clickhouse.WithSettings(clickhouse.Settings{"max_rows_to_read": 200_000}))
	result, err := query.NewReader(db).Query(bounded, buildID, table, query.Request{
		Scope: query.Scope{Regions: []int32{1, 2}},
		Where: []query.Clause{{{Column: "id", Op: query.Greater, Values: []any{int64(400_000)}}}},
		Limit: 100,
	})
	if err != nil {
		t.Fatalf("keyset page: %v", err)
	}
	if len(result.Rows) != 100 || result.Rows[0][0] != int64(400_002) {
		t.Fatalf("rows = %d, first = %v", len(result.Rows), result.Rows[0])
	}
}

func TestRowsSpanningRegionsAreVisibleThroughAnyOfThem(t *testing.T) {
	t.Parallel()
	db, buildID := signals(t)
	table := module.Table{Name: "signals", Columns: signalColumns, Regions: "region_ids", Key: []string{"id"}}

	tests := []struct {
		name  string
		scope query.Scope
		want  []int64
	}{
		{"all regions", query.Scope{AllRegions: true}, []int64{1, 2, 3}},
		{"one of a row's regions", query.Scope{Regions: []int32{3}}, []int64{2}},
		{"several regions", query.Scope{Regions: []int32{1, 2}}, []int64{1, 2}},
		// A row that belongs to no region is visible only to an unrestricted caller.
		{"a region no row has", query.Scope{Regions: []int32{9}}, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := queryIDs(t, db, buildID, table, query.Request{Scope: test.scope})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestTablesWithoutRegionsNeedAnAllRegionsScopeUnlessNational(t *testing.T) {
	t.Parallel()
	db, buildID := signals(t)
	restricted := query.Request{Scope: query.Scope{Regions: []int32{1}}}

	unscoped := module.Table{Name: "signals", Columns: signalColumns, Key: []string{"id"}}
	if _, err := queryIDs(t, db, buildID, unscoped, restricted); !errors.Is(err, query.ErrScope) {
		t.Fatalf("restricted read of a table without regions: got %v, want ErrScope", err)
	}
	if got, err := queryIDs(t, db, buildID, unscoped, query.Request{Scope: query.Scope{AllRegions: true}}); err != nil || len(got) != 3 {
		t.Fatalf("unrestricted read: %v, %v", got, err)
	}

	national := module.Table{Name: "signals", Columns: signalColumns, National: true, Key: []string{"id"}}
	if got, err := queryIDs(t, db, buildID, national, restricted); err != nil || len(got) != 3 {
		t.Fatalf("restricted read of a national table: %v, %v", got, err)
	}
}

func TestListColumnsMatchWhenAnyElementMatches(t *testing.T) {
	t.Parallel()
	db, buildID := signals(t)
	table := module.Table{Name: "signals", Columns: signalColumns, Regions: "region_ids", Key: []string{"id"}}

	tests := []struct {
		name      string
		condition query.Condition
		want      []int64
	}{
		{"prefix of a text element ignores case", query.Condition{Column: "tender_numbers", Op: query.StartsWith, Values: []any{"абв"}}, []int64{1}},
		{"prefix must start an element", query.Condition{Column: "tender_numbers", Op: query.StartsWith, Values: []any{"100"}}, nil},
		{"substring of a text element", query.Condition{Column: "tender_numbers", Op: query.Contains, Values: []any{"-200"}}, []int64{2}},
		{"prefix of a number element", query.Condition{Column: "contract_ids", Op: query.StartsWith, Values: []any{"600"}}, []int64{2}},
		{"exact element", query.Condition{Column: "contract_ids", Op: query.HasAny, Values: []any{int64(5002), int64(7)}}, []int64{1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := queryIDs(t, db, buildID, table, query.Request{
				Scope: query.Scope{AllRegions: true},
				Where: []query.Clause{{test.condition}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}
