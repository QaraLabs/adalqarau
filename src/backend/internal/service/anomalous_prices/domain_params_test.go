package anomalousprices

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildQueryParamsIncludesPriceSources(t *testing.T) {
	t.Parallel()

	params := buildQueryParams(GetParams{})

	assert.Equal(t, priceSourceGoszakup, params.GoszakupSource)
	assert.Equal(t, priceSourceEnstru, params.EnstruSource)
}

func TestAnomalousPricesStatementTimeoutIsServiceOwned(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "0", anomalousPricesStatementTimeout)
}
