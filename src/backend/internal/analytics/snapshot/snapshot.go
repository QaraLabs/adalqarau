// Package snapshot implements the build step that freezes ingested facts.
package snapshot

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
)

// StepName identifies the snapshot step in the build registry.
const StepName = "snapshot"

//go:embed sql/*.sql
var statements embed.FS

// Run copies the current state of every fact table into the build, so every
// later step and every query of the build reads the same data no matter what
// is ingested meanwhile. It returns the number of contracts frozen.
func Run(ctx context.Context, db *chdb.DB, buildID string) (uint64, error) {
	return run(ctx, db, buildID, chdb.BatchSize)
}

// run is Run with the batch size as a parameter, so tests can copy in many
// small batches.
func run(ctx context.Context, db *chdb.DB, buildID string, batch uint64) (uint64, error) {
	names, err := fs.Glob(statements, "sql/*.sql")
	if err != nil {
		return 0, fmt.Errorf("snapshot: list statements: %w", err)
	}
	// File names are numbered: child tables select through the frozen
	// contracts table, so order matters.
	sort.Strings(names)

	// A statement that names a range of contracts or tenders runs once per
	// range. Choosing current snapshots holds a set of their keys, and
	// removing repeated child rows holds every child key, so a range keeps
	// memory to the size of a batch. The ranges come from the landing tables,
	// before anything is frozen; they cover every identifier, so how they are
	// cut never changes what is copied.
	contracts, err := db.KeyRanges(ctx, db.Base()+".contract_snapshots", "id", batch)
	if err != nil {
		return 0, fmt.Errorf("snapshot: %w", err)
	}
	tenders, err := db.KeyRanges(ctx, db.Base()+".tender_snapshots", "trd_buy_id", batch)
	if err != nil {
		return 0, fmt.Errorf("snapshot: %w", err)
	}
	batched := map[string][]chdb.KeyRange{"contract": contracts, "tender": tenders}

	for _, name := range names {
		content, readErr := statements.ReadFile(name)
		if readErr != nil {
			return 0, fmt.Errorf("snapshot: read %s: %w", name, readErr)
		}
		for i, statement := range chdb.SplitStatements(string(content)) {
			rendered := db.Render(statement, buildID)
			ranges := []chdb.KeyRange{{}}
			var key string
			for k, r := range batched {
				if strings.Contains(statement, "@"+k+"_from") {
					key, ranges = k, r
				}
			}
			for _, r := range ranges {
				var args []any
				if key != "" {
					args = []any{clickhouse.Named(key+"_from", r.From), clickhouse.Named(key+"_to", r.To)}
				}
				if err = db.Exec(ctx, rendered, args...); err != nil {
					return 0, fmt.Errorf("snapshot: %s: statement %d: %w", name, i+1, err)
				}
			}
		}
	}

	var frozen uint64
	row := db.QueryRow(ctx, db.Render("SELECT count() FROM ${build}.contracts", buildID))
	if err = row.Scan(&frozen); err != nil {
		return 0, fmt.Errorf("snapshot: count contracts: %w", err)
	}
	return frozen, nil
}
