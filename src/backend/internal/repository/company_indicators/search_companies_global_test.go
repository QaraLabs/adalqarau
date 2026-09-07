package companyindicators

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	contextinfo "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompanySearchGlobalQueriesRequireAllRegionAccess(t *testing.T) {
	for _, scope := range []struct {
		name    string
		regions region.Regions
		missing bool
		global  bool
	}{
		{name: "national", global: true},
		{name: "national sentinel", regions: region.Regions{0}, global: true},
		{name: "regional", regions: region.Regions{1}},
		{name: "missing context", missing: true},
	} {
		t.Run(scope.name, func(t *testing.T) {
			ctx := t.Context()
			if !scope.missing {
				ctx = contextinfo.SetContextInfo(ctx, contextinfo.ContextInfo{Regions: scope.regions})
			}
			for _, query := range []struct {
				query    string
				sort     model.CompanySearchSort
				excluded []model.IndicatorType
				name     string
			}{
				{query: "111111111111", name: "SearchCompaniesByExactBin"},
				{query: "111", name: "SearchCompaniesByBinPrefix"},
				{query: "Каз", name: "SearchCompaniesByName"},
				{name: "ListTopCompaniesByCountNoExclusions"},
				{excluded: []model.IndicatorType{model.IndicatorContractSumIncrease}, name: "ListTopCompaniesByCountWithoutContractSumIncrease"},
				{excluded: []model.IndicatorType{model.IndicatorSuperDumping}, name: "ListTopCompaniesByCount"},
				{sort: model.CompanySearchSortRiskScore, name: "ListTopCompaniesByRisk"},
			} {
				pool := &queryPoolStub{}
				repository := NewCompanyIndicatorsRepository(db.New(pool))
				_, err := repository.SearchCompanies(ctx, query.query, query.excluded, query.sort, 2, 20, 40)
				require.NoError(t, err)
				require.Len(t, pool.queryCalls, 1)
				name := query.name
				if scope.global {
					name += "Global"
				}
				assert.Contains(t, pool.queryCalls[0].query, "-- name: "+name+" :many")
			}
		})
	}
}
