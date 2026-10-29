// Package modtest runs modules for tests: on fixtures in a fresh database, or
// on the real-data slice when a parity server is configured.
package modtest

import (
	"context"
	"os"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/ingest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/query"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/snapshot"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// Fixtures are the facts a test ingests before building.
type Fixtures struct {
	Contracts []*argusv1.ContractSnapshot
	Tenders   []*argusv1.TenderSnapshot
}

// Step is one module to compute with its parameters.
type Step struct {
	Module module.Module
	Params map[string]float64
}

// Built is a build a test can read.
type Built struct {
	DB      *chdb.DB
	BuildID string
}

// Run ingests the fixtures into a fresh database, freezes them, and computes
// the steps in order. A module's requirements must be listed before it.
func Run(t *testing.T, fixtures Fixtures, steps ...Step) *Built {
	t.Helper()
	ctx := context.Background()
	db := chtest.Open(t)
	built := &Built{DB: db, BuildID: "t"}

	store := ingest.NewStore(db)
	if err := store.Contracts(ctx, fixtures.Contracts); err != nil {
		t.Fatalf("ingest contracts: %v", err)
	}
	if err := store.TenderParticipants(ctx, fixtures.Tenders); err != nil {
		t.Fatalf("ingest tenders: %v", err)
	}
	if err := db.Exec(ctx, db.Render("CREATE DATABASE ${build}", built.BuildID)); err != nil {
		t.Fatalf("create build database: %v", err)
	}
	if _, err := snapshot.Run(ctx, db, built.BuildID); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	built.compute(t, steps)
	return built
}

// OnSlice computes the steps in the shared build of the real-data slice and
// returns it. The test is skipped unless ARGUS_PARITY_CLICKHOUSE_ADDR names
// the parity server (user "argus", password from
// ARGUS_PARITY_CLICKHOUSE_PASSWORD). The build is ARGUS_PARITY_BUILD, by
// default "slice"; its snapshot must already exist.
func OnSlice(t *testing.T, steps ...Step) *Built {
	t.Helper()
	addr := os.Getenv("ARGUS_PARITY_CLICKHOUSE_ADDR")
	if addr == "" {
		t.Skip("set ARGUS_PARITY_CLICKHOUSE_ADDR to compute on the real-data slice")
	}
	buildID := os.Getenv("ARGUS_PARITY_BUILD")
	if buildID == "" {
		buildID = "slice"
	}
	db, err := chdb.Open(context.Background(), chdb.Options{
		Addr:     addr,
		Username: "argus",
		Password: os.Getenv("ARGUS_PARITY_CLICKHOUSE_PASSWORD"),
		Database: "argus",
	})
	if err != nil {
		t.Fatalf("open parity server: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	built := &Built{DB: db, BuildID: buildID}
	built.compute(t, steps)
	return built
}

func (b *Built) compute(t *testing.T, steps []Step) {
	t.Helper()
	for _, step := range steps {
		if err := step.Module.Validate(); err != nil {
			t.Fatalf("module %s: %v", step.Module.Name, err)
		}
		rows, err := step.Module.Compute(context.Background(), b.DB, b.BuildID, step.Params)
		if err != nil {
			t.Fatalf("compute %s: %v", step.Module.Name, err)
		}
		t.Logf("%s: %d rows", step.Module.Name, rows)
	}
}

// Rows reads every row of a declared table through the same reader the
// service uses, in key order, as column-name to value maps. Reading through
// the reader also proves that the declaration matches what the step wrote.
func (b *Built) Rows(t *testing.T, table module.Table) []map[string]any {
	t.Helper()
	var all []map[string]any
	err := query.NewReader(b.DB).Export(context.Background(), b.BuildID, table,
		query.Request{Scope: query.Scope{AllRegions: true}},
		func(columns []string, rows [][]any) error {
			for _, row := range rows {
				named := make(map[string]any, len(columns))
				for i, column := range columns {
					named[column] = row[i]
				}
				all = append(all, named)
			}
			return nil
		})
	if err != nil {
		t.Fatalf("read %s: %v", table.Name, err)
	}
	return all
}
