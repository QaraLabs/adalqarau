// Package modtest runs modules for tests on fixtures in a fresh database.
package modtest

import (
	"context"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/ingest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/snapshot"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// Fixtures are the facts a test ingests before building.
type Fixtures struct {
	Contracts []*analyticsv1.ContractSnapshot
	Tenders   []*analyticsv1.TenderSnapshot
	// Prepare stores what the fields above cannot express, such as a sequence
	// of generations, before the snapshot.
	Prepare func(context.Context, *ingest.Store) error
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
	if fixtures.Prepare != nil {
		if err := fixtures.Prepare(ctx, store); err != nil {
			t.Fatalf("prepare fixtures: %v", err)
		}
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

// Found tells whether a caller restricted to a region finds a row of the table
// by a condition.
func (b *Built) Found(t *testing.T, table module.Table, region int32, condition query.Condition) bool {
	t.Helper()
	result, err := query.NewReader(b.DB).Query(context.Background(), b.BuildID, table, query.Request{
		Scope: query.Scope{Regions: []int32{region}},
		Where: []query.Clause{{condition}},
		Limit: 1,
	})
	if err != nil {
		t.Fatalf("search %s by %s: %v", table.Name, condition.Column, err)
	}
	return len(result.Rows) > 0
}
