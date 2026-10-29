package argus

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

// Modules of the company pages besides their appearances.
const (
	// ModuleCompanyIndicatorCounts routes the signal counts of a company,
	// the years they cover, their freshness, and the company search, whose
	// rows carry the risk.
	ModuleCompanyIndicatorCounts = "company_indicator_counts"
	// ModuleCompanyRisk routes a company's risk summary and trend.
	ModuleCompanyRisk = "company_risk"
)

// companyCountsRouted serves the counts, the search, and their freshness
// from Argus. Report caching, access checks, and appearances stay with the
// embedded repository.
type companyCountsRouted struct {
	companyindicatorsservice.Repository
	reads *argusadapter.CompanyCountReads
}

func (r companyCountsRouted) GetCompanyIndicatorsSummary(
	ctx context.Context, bin string, year int32,
) (*companyindicatorsmodel.IndicatorSummary, error) {
	return r.reads.GetCompanyIndicatorsSummary(ctx, bin, year)
}

func (r companyCountsRouted) SearchCompanies(
	ctx context.Context,
	query string,
	excludedIndicators []companyindicatorsmodel.IndicatorType,
	sortBy companyindicatorsmodel.CompanySearchSort,
	minimumSignalCount int32,
	limit, offset uint64,
) (*companyindicatorsmodel.SearchCompaniesResult, error) {
	return r.reads.SearchCompanies(ctx, query, excludedIndicators, sortBy, minimumSignalCount, limit, offset)
}

func (r companyCountsRouted) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return r.reads.GetLastUpdatedAt(ctx)
}

func (r companyCountsRouted) ListFilterYears(ctx context.Context) ([]int32, error) {
	return r.reads.ListFilterYears(ctx)
}

// companyRiskRouted serves the risk summary of a company from Argus.
type companyRiskRouted struct {
	companyindicatorsservice.Repository
	reads *argusadapter.CompanyRiskReads
}

func (r companyRiskRouted) GetCompanyRiskSummary(
	ctx context.Context, bin string, year int32,
) (*companyindicatorsmodel.RiskSummary, error) {
	return r.reads.GetCompanyRiskSummary(ctx, bin, year)
}

// CompanyIndicatorsRepository returns the repository the company-indicators
// service reads through: each company module routed to Argus is served there,
// and the rest by postgres.
func CompanyIndicatorsRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres companyindicatorsservice.Repository,
) companyindicatorsservice.Repository {
	repository := postgres
	if routed(cfg, client, ModuleCompanyAppearances) {
		repository = companyAppearancesRouted{Repository: repository, reads: client.CompanyAppearanceReads()}
	}
	if routed(cfg, client, ModuleCompanyIndicatorCounts) {
		repository = companyCountsRouted{Repository: repository, reads: client.CompanyCountReads()}
	}
	if routed(cfg, client, ModuleCompanyRisk) {
		repository = companyRiskRouted{Repository: repository, reads: client.CompanyRiskReads()}
	}
	return repository
}
