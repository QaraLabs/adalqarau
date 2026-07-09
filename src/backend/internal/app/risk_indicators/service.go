package riskindicators

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/risk_indicators/v1/risk_indicatorsv1connect"
	riskindicators "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
)

type Implementation struct {
	svc *riskindicators.Service
}

var _ risk_indicatorsv1connect.RiskIndicatorsServiceHandler = (*Implementation)(nil)

func NewRiskIndicatorsServiceServer(svc *riskindicators.Service) *Implementation {
	return &Implementation{svc: svc}
}
