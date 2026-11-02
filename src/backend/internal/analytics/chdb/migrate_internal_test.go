package chdb

import (
	"slices"
	"testing"
)

func TestSplitStatements(t *testing.T) {
	t.Parallel()

	content := `-- A comment with a semicolon; in the middle.
CREATE TABLE a (
    x Int64
) ENGINE = MergeTree
ORDER BY x;

CREATE TABLE b (y String) ENGINE = MergeTree ORDER BY y;
`
	got := SplitStatements(content)
	want := []string{
		"-- A comment with a semicolon; in the middle.\nCREATE TABLE a (\n    x Int64\n) ENGINE = MergeTree\nORDER BY x",
		"CREATE TABLE b (y String) ENGINE = MergeTree ORDER BY y",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
