package superdumping_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/superdumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
)

// TestParityOnSlice computes the indicator on the real-data slice with
// production thresholds. Compare the table with PostgreSQL afterwards; see
// src/backend/internal/argus/README.md.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{
		Module: superdumping.Module,
		Params: map[string]float64{"sum_threshold": 10_000_000, "percentage_threshold": 20},
	})
	if rows := built.Rows(t, superdumping.Module.Tables[0]); len(rows) == 0 {
		t.Fatal("no rows on the slice")
	}
}
