package companyindicators

import (
	"context"

	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1/company_indicatorsv1connect"
	companyindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

type companyIndicatorsService interface {
	GenerateCompanyReport(context.Context, companyindicatorsservice.GenerateReportCommand) (*companyindicatorsservice.GenerateReportResult, error)
	GetCompanyIndicators(context.Context, companyindicatorsservice.GetCompanyIndicatorsRequest) (*companyindicatorsservice.GetCompanyIndicatorsResult, error)
	GetCompanyIndicatorsSummary(context.Context, companyindicatorsservice.GetCompanyIndicatorsSummaryRequest) (*companyindicatorsservice.GetCompanyIndicatorsSummaryResult, error)
	ListFilterYears(context.Context) ([]int32, error)
	ListMyCompanyReports(context.Context) ([]companyindicatorsmodel.UserReportResult, error)
	SearchCompanies(context.Context, companyindicatorsmodel.SearchCompaniesRequest) (*companyindicatorsmodel.SearchCompaniesResult, error)
}

type Implementation struct {
	svc companyIndicatorsService
}

// Ensure Implementation implements the Connect handler interface.
var _ company_indicatorsv1connect.CompanyIndicatorsServiceHandler = (*Implementation)(nil)

func NewCompanyIndicatorsServiceServer(svc companyIndicatorsService) *Implementation {
	return &Implementation{svc: svc}
}
