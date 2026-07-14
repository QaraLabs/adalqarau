package companyindicators

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchCompaniesPassesRiskLabelsToEveryQueryPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		query  string
		sortBy int32
	}{
		{name: "top by count", sortBy: 1},
		{name: "top by risk", sortBy: 2},
		{name: "exact BIN", query: "123456789012"},
		{name: "BIN prefix", query: "1234"},
		{name: "company name", query: "company"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			pool := &statusFilterPoolStub{}
			repository := NewCompanyIndicatorsRepository(db.New(pool))
			repository.riskViewsKnownPopulated = true

			_, err := repository.SearchCompanies(t.Context(), test.query, nil, test.sortBy, 10, 0)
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
