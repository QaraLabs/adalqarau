package companyrisk_test

import (
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/projections/companyrisk"
)

// TestParityOnSlice computes the projection on the real-data slice from the
// scores already in the slice build and the score history of its base
// database. The slice's history was recorded on 14 October 2026 in
// Kazakhstan, so the build stands for that morning. Compare the tables with
// PostgreSQL afterwards; see internal/argus/PORTING.md.
func TestParityOnSlice(t *testing.T) {
	sliceAsOf := time.Date(2026, 10, 14, 8, 33, 46, 0, time.UTC)
	built := modtest.OnSlice(t, modtest.Step{
		Module: companyrisk.Module,
		Params: map[string]float64{companyrisk.ParamAsOf: float64(sliceAsOf.Unix())},
	})
	for _, table := range companyrisk.Module.Tables {
		if rows := built.Rows(t, table); len(rows) == 0 {
			t.Errorf("%s: no rows on the slice", table.Name)
		}
	}
}
