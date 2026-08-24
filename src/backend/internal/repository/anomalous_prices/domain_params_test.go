package anomalousprices

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	serviceanomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/stretchr/testify/assert"
)

func TestBuildQueryParamsIncludesPriceSources(t *testing.T) {
	t.Parallel()

	params := buildQueryParams(serviceanomalousprices.GetParams{})

	assert.Equal(t, priceSourceGoszakup, params.GoszakupSource)
	assert.Equal(t, priceSourceEnstru, params.EnstruSource)
}

func TestDefaultFastPath(t *testing.T) {
	t.Parallel()

	base := db.GetAnomalousPricesParams{
		YearIds: []int32{2026}, SortField: defaultDeviationSortField,
	}
	tests := []struct {
		name   string
		params db.GetAnomalousPricesParams
		want   bool
	}{
		{name: "year", params: base, want: true},
		{name: "year and region", params: func() db.GetAnomalousPricesParams {
			params := base
			params.RegionIds = []int32{1}
			return params
		}(), want: true},
		{name: "year and multiple allowed regions", params: func() db.GetAnomalousPricesParams {
			params := base
			params.RegionIds = []int32{1, 2, 3}
			return params
		}(), want: true},
		{name: "all years", params: db.GetAnomalousPricesParams{
			SortField: defaultDeviationSortField,
		}, want: false},
		{name: "advanced filter", params: func() db.GetAnomalousPricesParams {
			params := base
			params.MonthIds = []int32{1}
			return params
		}(), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isDefaultFastPath(tt.params))
		})
	}
}

func TestAnomalousPricesStatementTimeoutIsRepositoryOwned(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "0", anomalousPricesStatementTimeout)
}
