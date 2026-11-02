package acceleratedpayments

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	svc *indicator.Service[analysis.ProblematicContract]
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.AcceleratedPaymentsServiceHandler = (*Implementation)(nil)

func NewProblematicContractServiceServer(svc *indicator.Service[analysis.ProblematicContract]) *Implementation {
	return &Implementation{svc: svc}
}
