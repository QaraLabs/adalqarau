package anomalousprices

import (
	"testing"

	serviceanomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/stretchr/testify/assert"
)

func TestBuildQueryParamsIncludesPriceSources(t *testing.T) {
	t.Parallel()

	params := buildQueryParams(serviceanomalousprices.GetParams{})

	assert.Equal(t, priceSourceGoszakup, params.GoszakupSource)
	assert.Equal(t, priceSourceEnstru, params.EnstruSource)
}

func TestAnomalousPricesStatementTimeoutIsRepositoryOwned(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "0", anomalousPricesStatementTimeout)
}
