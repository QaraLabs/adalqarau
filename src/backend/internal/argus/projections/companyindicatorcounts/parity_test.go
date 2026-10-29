package companyindicatorcounts_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/companyindicatorcounts"
)

// TestParityOnSlice computes the counts on the real-data slice from the
// indicator tables already there. Compare them with PostgreSQL afterwards;
// see PORTING.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{Module: companyindicatorcounts.Module})
	for _, table := range companyindicatorcounts.Module.Tables {
		if rows := built.Rows(t, table); len(rows) == 0 {
			t.Fatalf("no rows in %s on the slice", table.Name)
		}
	}
}
