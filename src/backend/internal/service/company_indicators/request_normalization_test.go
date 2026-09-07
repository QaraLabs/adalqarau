package companyindicators

import (
	"math"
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

func TestNormalizeIndicatorDetailsRequestBoundsPagination(t *testing.T) {
	t.Parallel()

	normalized, err := normalizeIndicatorDetailsRequest(GetCompanyIndicatorsRequest{
		BIN: "123", Year: 2024, Page: 2, Limit: 1001,
	})

	require.NoError(t, err)
	assert.Equal(t, int32(2), normalized.Page)
	assert.Equal(t, int32(1000), normalized.Limit)
}

func TestNormalizeIndicatorDetailsRequestRejectsOffsetOverflow(t *testing.T) {
	t.Parallel()

	_, err := normalizeIndicatorDetailsRequest(GetCompanyIndicatorsRequest{
		BIN: "123", Year: 2024, Page: math.MaxInt32, Limit: 2,
	})

	require.Error(t, err)
}

func TestNormalizeIndicatorDetailsRequestAllYears(t *testing.T) {
	for _, year := range []int32{0, 2026, -1} {
		normalized, err := normalizeIndicatorDetailsRequest(GetCompanyIndicatorsRequest{BIN: "123", Year: year})
		if year < 0 {
			require.Error(t, err)
			continue
		}
		require.NoError(t, err)
		assert.Equal(t, year, normalized.Year)
	}
}
