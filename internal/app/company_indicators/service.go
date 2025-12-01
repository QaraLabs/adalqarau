package company_indicators

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/company_indicators/v1"
	"github.com/DACA-Project/daca-api/internal/service/company_indicators"
)

type Implementation struct {
	pb.UnimplementedCompanyIndicatorsServiceServer
	svc *company_indicators.Service
}

func NewCompanyIndicatorsServiceServer(svc *company_indicators.Service) *Implementation {
	return &Implementation{svc: svc}
}
