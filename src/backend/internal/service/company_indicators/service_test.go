package companyindicators_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	svc "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockRepository struct {
	getCompanyIndicators func(context.Context, string, int32, *companyindicators.IndicatorType, uint64, uint64) ([]companyindicators.IndicatorAppearance, error)
	getSummary           func(context.Context, string, int32) (*companyindicators.IndicatorSummary, error)
	getRisk              func(context.Context, string, int32) (*companyindicators.RiskSummary, error)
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

func (*mockRepository) SearchCompanies(context.Context, string, []pbshared.SortIndicator, int32, int32, uint64, uint64) (*companyindicators.SearchCompaniesResult, error) {
	return nil, errors.New("not implemented")
}

func (*mockRepository) GetLastUpdatedAt(context.Context) (*time.Time, error) {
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

	service := svc.NewCompanyIndicatorsService(repo, companies)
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

func TestServiceGetCompanyIndicatorsValidationAndErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		request   svc.GetCompanyIndicatorsRequest
		repo      *mockRepository
		companies *mockCompanyRepository
	}{
		{name: "empty BIN", request: svc.GetCompanyIndicatorsRequest{Year: 2024}, repo: &mockRepository{}, companies: &mockCompanyRepository{}},
		{name: "missing year", request: svc.GetCompanyIndicatorsRequest{BIN: "123"}, repo: &mockRepository{}, companies: &mockCompanyRepository{getCompany: func(context.Context, string) (*company.Company, error) { return &company.Company{BIN: "123"}, nil }}},
		{name: "company error", request: svc.GetCompanyIndicatorsRequest{BIN: "123", Year: 2024}, repo: &mockRepository{}, companies: &mockCompanyRepository{getCompany: func(context.Context, string) (*company.Company, error) { return nil, errors.New("company") }}},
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
			result, err := svc.NewCompanyIndicatorsService(tt.repo, tt.companies).GetCompanyIndicators(t.Context(), tt.request)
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
	service := svc.NewCompanyIndicatorsService(repo, successfulCompanyRepository())

	result, err := service.GetCompanyIndicatorsSummary(t.Context(), svc.GetCompanyIndicatorsSummaryRequest{BIN: "123", Year: 2024})

	require.NoError(t, err)
	assert.Equal(t, int32(2024), capturedYear)
	assert.Equal(t, int32(7), result.Summary.TotalCount)
	assert.Equal(t, int32(42), result.Risk.RiskScore)
	assert.Equal(t, "123", result.Company.BIN)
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
