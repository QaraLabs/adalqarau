package companyindicators

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1/company_indicatorsv1connect"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
)

type Implementation struct {
	svc *company_indicators.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ company_indicatorsv1connect.CompanyIndicatorsServiceHandler = (*Implementation)(nil)

func NewCompanyIndicatorsServiceServer(svc *company_indicators.Service) *Implementation {
	return &Implementation{svc: svc}
}
