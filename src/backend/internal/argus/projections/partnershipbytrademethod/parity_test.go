package partnershipbytrademethod_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/partnershipbytrademethod"
)

// TestParityOnSlice computes the projection on the real-data slice with
// production parameters. Compare its tables with PostgreSQL afterwards; see
// internal/argus/PORTING.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{
		Module: partnershipbytrademethod.Module,
		Params: map[string]float64{"min_year": 2016, "max_year": 2026},
	})
	for _, table := range partnershipbytrademethod.Module.Tables {
		if rows := built.Rows(t, table); len(rows) == 0 {
			t.Errorf("%s: no rows on the slice", table.Name)
		}
	}
}
