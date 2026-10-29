package tendercompetition_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/tendercompetition"
)

// TestParityOnSlice computes the projection on the real-data slice with
// production parameters. Compare its tables with PostgreSQL afterwards; see
// internal/argus/PORTING.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{
		Module: tendercompetition.Module,
		Params: map[string]float64{"max_participants": 10, "min_year": 2016, "max_year": 2026},
	})
	for _, table := range tendercompetition.Module.Tables {
		if rows := built.Rows(t, table); len(rows) == 0 {
			t.Errorf("%s: no rows on the slice", table.Name)
		}
	}
}
