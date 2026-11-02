package companyindicators_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	rnumodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
	svc "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	contextinfo "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockRepository struct {
	getCompanyIndicators func(context.Context, string, int32, *companyindicators.IndicatorType, uint64, uint64) ([]companyindicators.IndicatorAppearance, error)
	getSummary           func(context.Context, string, int32) (*companyindicators.IndicatorSummary, error)
	getRisk              func(context.Context, string, int32) (*companyindicators.RiskSummary, error)
	searchCompanies      func(context.Context, string, []companyindicators.IndicatorType, companyindicators.CompanySearchSort, int32, uint64, uint64) (*companyindicators.SearchCompaniesResult, error)
	getLastUpdated       func(context.Context) (*time.Time, error)
}

type testReportDependencies struct{}

type rnuRepositoryStub struct {
	regions []int32
	all     bool
}

func (r *rnuRepositoryStub) ListCompany(_ context.Context, _ string, regions []int32, all bool) ([]rnumodel.Entry, error) {
	r.regions, r.all = regions, all
	return []rnumodel.Entry{{SourceEntryID: "rnu-1"}}, nil
}

func (*testReportDependencies) UploadFile(context.Context, string, string, []byte, string) (string, error) {
	return "", nil
}
func (*testReportDependencies) PresignFileDownload(context.Context, string, string, time.Duration) (string, error) {
	return "", nil
}
func (*testReportDependencies) FileExists(context.Context, string, string) (bool, error) {
	return false, nil
}
func (*testReportDependencies) GetBucket() string { return "test" }
func (*testReportDependencies) GetDailyCompanyReport(context.Context, string, time.Time, string, string) (string, string, time.Time, error) {
	return "", "", time.Time{}, nil
}
func (*testReportDependencies) UpsertDailyCompanyReport(context.Context, string, time.Time, string, string, string, string, string) error {
	return nil
}
func (*testReportDependencies) ListUserReports(context.Context, string) ([]companyindicators.UserReport, error) {
	return nil, nil
}
func (*testReportDependencies) RenderCompanyReport(svc.CompanyReportDocument) ([]byte, error) {
	return nil, nil
}

func newTestCompanyIndicatorsService(t *testing.T, repo svc.Repository, companies svc.CustomerSupplierRepository) *svc.Service {
	t.Helper()
	reportDeps := &testReportDependencies{}
	service, err := svc.NewCompanyIndicatorsService(svc.ServiceDependencies{
		Logger: slog.New(slog.DiscardHandler), Repository: repo, CustomerSupplierRepository: companies,
		ReportStorage: reportDeps, ReportCacheRepository: reportDeps, ReportRenderer: reportDeps,
		ReportNotifier: svc.NoopCompanyReportNotifier{},
	})
	require.NoError(t, err)
	return service
}

func TestNewCompanyIndicatorsServiceValidatesDependencies(t *testing.T) {
	t.Parallel()

	reportDeps := &testReportDependencies{}
	valid := svc.ServiceDependencies{
		Logger: slog.New(slog.DiscardHandler), Repository: &mockRepository{}, CustomerSupplierRepository: successfulCompanyRepository(),
		ReportStorage: reportDeps, ReportCacheRepository: reportDeps, ReportRenderer: reportDeps,
		ReportNotifier: svc.NoopCompanyReportNotifier{},
	}
	tests := []struct {
		name   string
		mutate func(*svc.ServiceDependencies)
	}{
		{name: "repository", mutate: func(deps *svc.ServiceDependencies) { deps.Repository = nil }},
		{name: "logger", mutate: func(deps *svc.ServiceDependencies) { deps.Logger = nil }},
		{name: "company repository", mutate: func(deps *svc.ServiceDependencies) { deps.CustomerSupplierRepository = nil }},
		{name: "storage", mutate: func(deps *svc.ServiceDependencies) { deps.ReportStorage = nil }},
		{name: "cache repository", mutate: func(deps *svc.ServiceDependencies) { deps.ReportCacheRepository = nil }},
		{name: "renderer", mutate: func(deps *svc.ServiceDependencies) { deps.ReportRenderer = nil }},
		{name: "notifier", mutate: func(deps *svc.ServiceDependencies) { deps.ReportNotifier = nil }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			deps := valid
			test.mutate(&deps)
			service, err := svc.NewCompanyIndicatorsService(deps)
			require.Error(t, err)
			assert.Nil(t, service)
		})
	}

	service, err := svc.NewCompanyIndicatorsService(valid)
	require.NoError(t, err)
	require.NotNil(t, service)
}

func (*mockRepository) AccessibleAdminGatedIndicators(context.Context) (map[companyindicators.IndicatorType]bool, error) {
	return map[companyindicators.IndicatorType]bool{}, nil
}

func (m *mockRepository) GetCompanyIndicators(ctx context.Context, bin string, year int32, indicatorType *companyindicators.IndicatorType, limit, offset uint64) ([]companyindicators.IndicatorAppearance, error) {
	if m.getCompanyIndicators == nil {
		return nil, errors.New("not implemented")
	}
	return m.getCompanyIndicators(ctx, bin, year, indicatorType, limit, offset)
}

func (m *mockRepository) GetCompanyIndicatorsSummary(ctx context.Context, bin string, year int32) (*companyindicators.IndicatorSummary, error) {
	if m.getSummary == nil {
		return nil, errors.New("not implemented")
	}
	return m.getSummary(ctx, bin, year)
}

func (m *mockRepository) GetCompanyRiskSummary(ctx context.Context, bin string, year int32) (*companyindicators.RiskSummary, error) {
	if m.getRisk == nil {
		return &companyindicators.RiskSummary{}, nil
	}
	return m.getRisk(ctx, bin, year)
}

func (m *mockRepository) SearchCompanies(ctx context.Context, query string, excluded []companyindicators.IndicatorType, sortBy companyindicators.CompanySearchSort, minimumSignalCount int32, limit, offset uint64) (*companyindicators.SearchCompaniesResult, error) {
	if m.searchCompanies == nil {
		return nil, errors.New("not implemented")
	}
	return m.searchCompanies(ctx, query, excluded, sortBy, minimumSignalCount, limit, offset)
}

func (m *mockRepository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	if m.getLastUpdated != nil {
		return m.getLastUpdated(ctx)
	}
	value := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	return &value, nil
}

func (*mockRepository) ListFilterYears(context.Context) ([]int32, error) { return nil, nil }

type mockCompanyRepository struct {
	getCompany   func(context.Context, string) (*company.Company, error)
	getCompanies func(context.Context, []string) (map[string]*company.Company, error)
}

func (m *mockCompanyRepository) GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error) {
	if m.getCompany == nil {
		return nil, errors.New("not implemented")
	}
	return m.getCompany(ctx, bin)
}

func (m *mockCompanyRepository) GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error) {
	if m.getCompanies == nil {
		return nil, errors.New("not implemented")
	}
	return m.getCompanies(ctx, bins)
}

func TestServiceGetCompanyIndicators(t *testing.T) {
	t.Parallel()

	indicatorType := companyindicators.IndicatorSuperDumping
	var capturedYear int32
	var capturedIndicator *companyindicators.IndicatorType
	var capturedLimit, capturedOffset uint64

	repo := &mockRepository{
		getCompanyIndicators: func(_ context.Context, _ string, year int32, indicator *companyindicators.IndicatorType, limit, offset uint64) ([]companyindicators.IndicatorAppearance, error) {
			capturedYear, capturedIndicator = year, indicator
			capturedLimit, capturedOffset = limit, offset
			return []companyindicators.IndicatorAppearance{{
				ID: 1, IndicatorType: companyindicators.IndicatorSuperDumping,
				Role: companyindicators.CompanyRoleSupplier, CounterpartyBIN: "987",
			}}, nil
		},
		getSummary: func(context.Context, string, int32) (*companyindicators.IndicatorSummary, error) {
			return &companyindicators.IndicatorSummary{TotalCount: 10, DumpingContractsCount: 5}, nil
		},
	}
	companies := &mockCompanyRepository{
		getCompany: func(_ context.Context, bin string) (*company.Company, error) {
			return &company.Company{BIN: bin, NameRu: "Компания", FullNameRu: "Полное имя"}, nil
		},
		getCompanies: func(context.Context, []string) (map[string]*company.Company, error) {
			return map[string]*company.Company{"987": {BIN: "987", NameRu: "Контрагент"}}, nil
		},
	}

	service := newTestCompanyIndicatorsService(t, repo, companies)
	result, err := service.GetCompanyIndicators(t.Context(), svc.GetCompanyIndicatorsRequest{
		BIN: "123", Year: 2024, IndicatorType: &indicatorType, Page: 2, Limit: 25,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "123", result.Company.BIN)
	require.Len(t, result.Appearances, 1)
	assert.Equal(t, "Контрагент", result.Appearances[0].CounterpartyName)
	assert.Equal(t, int32(2), result.Page.CurrentPage)
	assert.Equal(t, int32(5), result.Page.TotalCount)
	assert.Equal(t, int32(2024), capturedYear)
	require.NotNil(t, capturedIndicator)
	assert.Equal(t, indicatorType, *capturedIndicator)
	assert.Equal(t, uint64(25), capturedLimit)
	assert.Equal(t, uint64(25), capturedOffset)
}

func TestSearchCompaniesIncludesPublishedIndicatorsForEveryUser(t *testing.T) {
	t.Parallel()

	repo := &mockRepository{
		searchCompanies: func(_ context.Context, _ string, excluded []companyindicators.IndicatorType, _ companyindicators.CompanySearchSort, _ int32, _ uint64, _ uint64) (*companyindicators.SearchCompaniesResult, error) {
			require.Empty(t, excluded)
			return &companyindicators.SearchCompaniesResult{
				Companies: []companyindicators.CompanyWithIndicatorCounts{{
					SeasonalYearEndSpike: 3,
					AnomalousPrepayment:  2,
					TotalCount:           5,
				}},
				TotalCount: 1,
			}, nil
		},
	}
	response, err := newTestCompanyIndicatorsService(t, repo, successfulCompanyRepository()).SearchCompanies(
		t.Context(),
		companyindicators.SearchCompaniesRequest{},
	)

	require.NoError(t, err)
	require.Len(t, response.Companies, 1)
	assert.Equal(t, int32(3), response.Companies[0].SeasonalYearEndSpike)
	assert.Equal(t, int32(2), response.Companies[0].AnomalousPrepayment)
}

func TestSearchCompaniesReturnsLastUpdatedRepositoryFailure(t *testing.T) {
	t.Parallel()

	repositoryErr := errors.New("last updated unavailable")
	repo := &mockRepository{
		searchCompanies: func(context.Context, string, []companyindicators.IndicatorType, companyindicators.CompanySearchSort, int32, uint64, uint64) (*companyindicators.SearchCompaniesResult, error) {
			return &companyindicators.SearchCompaniesResult{}, nil
		},
		getLastUpdated: func(context.Context) (*time.Time, error) {
			return nil, repositoryErr
		},
	}

	response, err := newTestCompanyIndicatorsService(t, repo, successfulCompanyRepository()).SearchCompanies(
		t.Context(),
		companyindicators.SearchCompaniesRequest{},
	)

	require.Error(t, err)
	assert.Nil(t, response)
	assert.ErrorIs(t, err, repositoryErr)
	assert.ErrorContains(t, err, "company_indicators.Service.SearchCompanies: get last updated")
}

func TestServiceGetCompanyIndicatorsValidationAndErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		request   svc.GetCompanyIndicatorsRequest
		repo      *mockRepository
		companies *mockCompanyRepository
	}{
		{name: "empty BIN", request: svc.GetCompanyIndicatorsRequest{Year: 2024}, repo: &mockRepository{}, companies: &mockCompanyRepository{}},
		{name: "negative year", request: svc.GetCompanyIndicatorsRequest{BIN: "123", Year: -1}, repo: &mockRepository{}, companies: &mockCompanyRepository{getCompany: func(context.Context, string) (*company.Company, error) { return &company.Company{BIN: "123"}, nil }}},
		{name: "company error", request: svc.GetCompanyIndicatorsRequest{BIN: "123", Year: 2024}, repo: &mockRepository{}, companies: &mockCompanyRepository{getCompany: func(context.Context, string) (*company.Company, error) { return nil, errors.New("company") }}},
		{name: "company not found", request: svc.GetCompanyIndicatorsRequest{BIN: "123", Year: 2024}, repo: &mockRepository{}, companies: &mockCompanyRepository{getCompany: func(context.Context, string) (*company.Company, error) { return nil, nil }}},
		{name: "repository error", request: svc.GetCompanyIndicatorsRequest{BIN: "123", Year: 2024}, repo: &mockRepository{getCompanyIndicators: func(context.Context, string, int32, *companyindicators.IndicatorType, uint64, uint64) ([]companyindicators.IndicatorAppearance, error) {
			return nil, errors.New("repository")
		}}, companies: successfulCompanyRepository()},
		{name: "enrichment error", request: svc.GetCompanyIndicatorsRequest{BIN: "123", Year: 2024}, repo: &mockRepository{getCompanyIndicators: func(context.Context, string, int32, *companyindicators.IndicatorType, uint64, uint64) ([]companyindicators.IndicatorAppearance, error) {
			return []companyindicators.IndicatorAppearance{{CounterpartyBIN: "987"}}, nil
		}}, companies: &mockCompanyRepository{getCompany: successfulCompanyRepository().getCompany, getCompanies: func(context.Context, []string) (map[string]*company.Company, error) {
			return nil, errors.New("enrichment")
		}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result, err := newTestCompanyIndicatorsService(t, tt.repo, tt.companies).GetCompanyIndicators(t.Context(), tt.request)
			require.Error(t, err)
			assert.Nil(t, result)
		})
	}
}

func TestServiceGetCompanyIndicatorsSummary(t *testing.T) {
	t.Parallel()

	var capturedYear int32
	repo := &mockRepository{
		getSummary: func(_ context.Context, _ string, year int32) (*companyindicators.IndicatorSummary, error) {
			capturedYear = year
			return &companyindicators.IndicatorSummary{TotalCount: 7}, nil
		},
		getRisk: func(context.Context, string, int32) (*companyindicators.RiskSummary, error) {
			return &companyindicators.RiskSummary{RiskScore: 42, RiskLevel: "medium"}, nil
		},
	}
	service := newTestCompanyIndicatorsService(t, repo, successfulCompanyRepository())

	result, err := service.GetCompanyIndicatorsSummary(t.Context(), svc.GetCompanyIndicatorsSummaryRequest{BIN: "123", Year: 2024})

	require.NoError(t, err)
	assert.Equal(t, int32(2024), capturedYear)
	assert.Equal(t, int32(7), result.Summary.TotalCount)
	assert.Equal(t, int32(42), result.Risk.RiskScore)
	assert.Equal(t, "123", result.Company.BIN)
}

func TestCompanySummaryScopesRNUToAuthenticatedRegions(t *testing.T) {
	repo := &mockRepository{
		getSummary: func(context.Context, string, int32) (*companyindicators.IndicatorSummary, error) {
			return &companyindicators.IndicatorSummary{}, nil
		},
		getRisk: func(context.Context, string, int32) (*companyindicators.RiskSummary, error) {
			return &companyindicators.RiskSummary{}, nil
		},
	}
	reportDeps := &testReportDependencies{}
	rnuRepo := &rnuRepositoryStub{}
	service, err := svc.NewCompanyIndicatorsService(svc.ServiceDependencies{
		Logger: slog.New(slog.DiscardHandler), Repository: repo, CustomerSupplierRepository: successfulCompanyRepository(),
		ReportStorage: reportDeps, ReportCacheRepository: reportDeps, ReportRenderer: reportDeps,
		ReportNotifier: svc.NoopCompanyReportNotifier{}, RNURepository: rnuRepo,
	})
	require.NoError(t, err)
	ctx := contextinfo.SetContextInfo(t.Context(), contextinfo.ContextInfo{
		UserID: 1, Username: "user", Regions: region.Regions{region.Astana},
	})

	result, err := service.GetCompanyIndicatorsSummary(ctx, svc.GetCompanyIndicatorsSummaryRequest{BIN: "123", Year: 2024})

	require.NoError(t, err)
	require.Len(t, result.RNUEntries, 1)
	require.Equal(t, []int32{int32(region.Astana)}, rnuRepo.regions)
	require.False(t, rnuRepo.all)
}

func TestGetCompanyIndicatorsFailsClosedWhenFreshnessUnavailable(t *testing.T) {
	t.Parallel()

	freshnessErr := errors.New("freshness unavailable")
	repo := &mockRepository{
		getCompanyIndicators: func(context.Context, string, int32, *companyindicators.IndicatorType, uint64, uint64) ([]companyindicators.IndicatorAppearance, error) {
			return nil, nil
		},
		getSummary: func(context.Context, string, int32) (*companyindicators.IndicatorSummary, error) {
			return &companyindicators.IndicatorSummary{}, nil
		},
		getLastUpdated: func(context.Context) (*time.Time, error) { return nil, freshnessErr },
	}

	result, err := newTestCompanyIndicatorsService(t, repo, successfulCompanyRepository()).GetCompanyIndicators(
		t.Context(), svc.GetCompanyIndicatorsRequest{BIN: "123", Year: 2024},
	)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, freshnessErr)
	assert.ErrorContains(t, err, "company_indicators.Service.GetCompanyIndicators: freshness")
}

func TestGetCompanyIndicatorsSummaryFailsClosedWhenFreshnessUnavailable(t *testing.T) {
	t.Parallel()

	freshnessErr := errors.New("freshness unavailable")
	repo := &mockRepository{
		getSummary: func(context.Context, string, int32) (*companyindicators.IndicatorSummary, error) {
			return &companyindicators.IndicatorSummary{}, nil
		},
		getRisk: func(context.Context, string, int32) (*companyindicators.RiskSummary, error) {
			return &companyindicators.RiskSummary{}, nil
		},
		getLastUpdated: func(context.Context) (*time.Time, error) { return nil, freshnessErr },
	}

	result, err := newTestCompanyIndicatorsService(t, repo, successfulCompanyRepository()).GetCompanyIndicatorsSummary(
		t.Context(), svc.GetCompanyIndicatorsSummaryRequest{BIN: "123", Year: 2024},
	)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, freshnessErr)
	assert.ErrorContains(t, err, "company_indicators.Service.GetCompanyIndicatorsSummary: freshness")
}

func successfulCompanyRepository() *mockCompanyRepository {
	return &mockCompanyRepository{
		getCompany: func(_ context.Context, bin string) (*company.Company, error) {
			return &company.Company{BIN: bin, NameRu: "Компания"}, nil
		},
		getCompanies: func(context.Context, []string) (map[string]*company.Company, error) {
			return map[string]*company.Company{}, nil
		},
	}
}

func (*testReportDependencies) AddCompanyReportRequester(context.Context, string, string, string) error {
	return nil
}

func TestCompanySummaryAllYearsAndNegativeYear(t *testing.T) {
	service := newTestCompanyIndicatorsService(t, &mockRepository{
		getSummary: func(_ context.Context, _ string, year int32) (*companyindicators.IndicatorSummary, error) {
			require.Zero(t, year)
			return &companyindicators.IndicatorSummary{TotalCount: 7}, nil
		},
		getRisk: func(_ context.Context, _ string, year int32) (*companyindicators.RiskSummary, error) {
			require.Zero(t, year)
			return &companyindicators.RiskSummary{}, nil
		},
	}, successfulCompanyRepository())
	result, err := service.GetCompanyIndicatorsSummary(t.Context(), svc.GetCompanyIndicatorsSummaryRequest{BIN: "123"})
	require.NoError(t, err)
	assert.Equal(t, int32(7), result.Summary.TotalCount)
	_, err = service.GetCompanyIndicatorsSummary(t.Context(), svc.GetCompanyIndicatorsSummaryRequest{BIN: "123", Year: -1})
	require.Error(t, err)
}
