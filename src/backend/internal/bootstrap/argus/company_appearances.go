package argus

import (
	"context"

	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

// ModuleCompanyAppearances routes the company page's per-indicator rows.
const ModuleCompanyAppearances = "company_appearances"

// companyAppearancesRouted serves the rows of one indicator from Argus when
// Argus has that indicator. The list across all indicators stays in
// PostgreSQL until every indicator is served, so it never silently drops one.
type companyAppearancesRouted struct {
	companyindicatorsservice.Repository
	reads *argusadapter.CompanyAppearanceReads
}

func (r companyAppearancesRouted) GetCompanyIndicators(
	ctx context.Context,
	bin string,
	year int32,
	indicatorType *companyindicatorsmodel.IndicatorType,
	limit, offset uint64,
) ([]companyindicatorsmodel.IndicatorAppearance, error) {
	if indicatorType != nil && argusadapter.CompanyAppearancesServed(*indicatorType) {
		return r.reads.GetCompanyIndicators(ctx, bin, year, indicatorType, limit, offset)
	}
	return r.Repository.GetCompanyIndicators(ctx, bin, year, indicatorType, limit, offset)
}
