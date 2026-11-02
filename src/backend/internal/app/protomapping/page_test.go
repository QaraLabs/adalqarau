package protomapping

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPageDescriptor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		limit      int32
		total      int64
		wantPages  int32
		wantTotals int32
	}{
		{name: "no rows", limit: 10, total: 0, wantPages: 0, wantTotals: 0},
		{name: "partial last page", limit: 10, total: 25, wantPages: 3, wantTotals: 25},
		{name: "exact multiple", limit: 10, total: 30, wantPages: 3, wantTotals: 30},
		{name: "no limit", limit: 0, total: 30, wantPages: 0, wantTotals: 30},
		{name: "largest count that fits", limit: 1, total: math.MaxInt32, wantPages: math.MaxInt32, wantTotals: math.MaxInt32},
		{name: "count past int32 saturates", limit: 100, total: math.MaxInt32 + 1, wantPages: 21474837, wantTotals: math.MaxInt32},
		{name: "pages past int32 saturate", limit: 1, total: math.MaxInt32 + 1, wantPages: math.MaxInt32, wantTotals: math.MaxInt32},
		{name: "largest count saturates", limit: 100, total: math.MaxInt64, wantPages: math.MaxInt32, wantTotals: math.MaxInt32},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := PageDescriptor(2, tt.limit, tt.total)

			assert.Equal(t, int32(2), got.GetCurrentPage())
			assert.Equal(t, tt.limit, got.GetCurrentLimit())
			assert.Equal(t, tt.wantPages, got.GetTotalPages())
			assert.Equal(t, tt.wantTotals, got.GetTotalCount())
		})
	}
}
