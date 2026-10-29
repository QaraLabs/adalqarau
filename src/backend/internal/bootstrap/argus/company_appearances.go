package argus

import (
	"context"

	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

// ModuleCompanyAppearances routes the company page's per-indicator rows.
const ModuleCompanyAppearances = "company_appearances"

// companyAppearancesRouted serves the rows of every indicator, one at a time
// or all together, from Argus. Argus serves every indicator of the page, so
// none of them falls back to PostgreSQL's indicator tables, which may no
// longer be refreshed.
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
	return r.reads.GetCompanyIndicators(ctx, bin, year, indicatorType, limit, offset)
}
