package companyindicators

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchCompaniesPassesRiskLabelsToEveryQueryPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		query  string
		sortBy companyindicatorsmodel.CompanySearchSort
	}{
		{name: "top by count", sortBy: companyindicatorsmodel.CompanySearchSortTotalIndicators},
		{name: "top by risk", sortBy: companyindicatorsmodel.CompanySearchSortRiskScore},
		{name: "exact BIN", query: "123456789012"},
		{name: "BIN prefix", query: "1234"},
		{name: "company name", query: "company"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			pool := &queryPoolStub{}
			repository := NewCompanyIndicatorsRepository(db.New(pool))

			_, err := repository.SearchCompanies(t.Context(), test.query, nil, test.sortBy, 0, 10, 0)
			require.NoError(t, err)
			require.Len(t, pool.queryCalls, 1)
			assert.Contains(t, pool.queryCalls[0].args, companyRiskHighThreshold)
			assert.Contains(t, pool.queryCalls[0].args, companyRiskMediumThreshold)
			assert.Contains(t, pool.queryCalls[0].args, riskLevelHigh)
			assert.Contains(t, pool.queryCalls[0].args, riskLevelMedium)
			assert.Contains(t, pool.queryCalls[0].args, riskLevelLow)
		})
	}
}
