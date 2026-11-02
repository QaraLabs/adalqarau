package export_test

import (
	"math"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/stretchr/testify/assert"
)

func TestNormalizePagination(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		page      int32
		limit     int32
		want      export.Pagination
		wantError error
	}{
		{name: "zero values use defaults", want: export.Pagination{Page: 1, Limit: 20}},
		{name: "maximum limit is retained", page: 2, limit: 1000, want: export.Pagination{Page: 2, Limit: 1000, Offset: 1000}},
		{name: "limit above maximum is clamped", page: 2, limit: 1001, want: export.Pagination{Page: 2, Limit: 1000, Offset: 1000}},
		{name: "largest safe offset", page: math.MaxInt32, limit: 1, want: export.Pagination{Page: math.MaxInt32, Limit: 1, Offset: math.MaxInt32 - 1}},
		{name: "offset overflow is rejected", page: math.MaxInt32, limit: 2, wantError: export.ErrPaginationOffsetOverflow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := export.NormalizePagination(tt.page, tt.limit)
			if tt.wantError != nil {
				assert.ErrorIs(t, err, tt.wantError)
				assert.Equal(t, export.Pagination{}, got)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

}

func TestCalculateOffsetSupportsExportLimitsAndRejectsOverflow(t *testing.T) {
	t.Parallel()

	offset, err := export.CalculateOffset(3, 4000)
	assert.NoError(t, err)
	assert.Equal(t, int32(8000), offset)

	_, err = export.CalculateOffset(600_000, 4000)
	assert.ErrorIs(t, err, export.ErrPaginationOffsetOverflow)
}
