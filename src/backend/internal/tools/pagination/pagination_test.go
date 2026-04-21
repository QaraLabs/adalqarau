package pagination_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/pagination"
	"github.com/stretchr/testify/assert"
)

func TestGetTotalPages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		totalCount int
		limit      int32
		want       int
	}{
		{
			name:       "exact division",
			totalCount: 100,
			limit:      10,
			want:       10,
		},
		{
			name:       "with remainder",
			totalCount: 105,
			limit:      10,
			want:       11,
		},
		{
			name:       "single page",
			totalCount: 5,
			limit:      10,
			want:       1,
		},
		{
			name:       "zero total count",
			totalCount: 0,
			limit:      10,
			want:       0,
		},
		{
			name:       "one item per page",
			totalCount: 7,
			limit:      1,
			want:       7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, pagination.GetTotalPages(tt.totalCount, tt.limit))
		})
	}
}
