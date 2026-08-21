package companyindicators

import (
	"testing"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeIndicatorDetailsRequest(t *testing.T) {
	t.Parallel()

	indicator := companyindicatorsmodel.IndicatorSeasonalYearEndSpike
	normalized, err := normalizeIndicatorDetailsRequest(GetCompanyIndicatorsRequest{
		BIN: "123", Year: 2024, Page: 3, Limit: 25, IndicatorType: &indicator,
	})

	require.NoError(t, err)
	assert.Equal(t, "123", normalized.BIN)
	assert.Equal(t, int32(2024), normalized.Year)
	assert.Equal(t, int32(3), normalized.Page)
	assert.Equal(t, int32(25), normalized.Limit)
	require.NotNil(t, normalized.IndicatorType)
	assert.Equal(t, companyindicatorsmodel.IndicatorSeasonalYearEndSpike, *normalized.IndicatorType)
}

func TestNormalizeIndicatorDetailsRequestDefaultsPagination(t *testing.T) {
	t.Parallel()

	normalized, err := normalizeIndicatorDetailsRequest(GetCompanyIndicatorsRequest{
		BIN: "123", Year: 2024,
	})

	require.NoError(t, err)
	assert.Equal(t, int32(1), normalized.Page)
	assert.Equal(t, int32(defaultPageLimit), normalized.Limit)
}
