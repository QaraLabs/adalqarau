package indicatorcounts_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/indicatorcounts"
)

// TestParityOnSlice computes the counts on the real-data slice from the
// indicator tables already there. Compare them with PostgreSQL afterwards;
// see PORTING.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{Module: indicatorcounts.Module, Params: map[string]float64{"min_year": 2016, "max_year": 2026}})
	for _, table := range indicatorcounts.Module.Tables {
		if rows := built.Rows(t, table); len(rows) == 0 {
			t.Fatalf("no rows in %s on the slice", table.Name)
		}
	}
}
