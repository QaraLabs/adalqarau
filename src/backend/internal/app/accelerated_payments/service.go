package acceleratedpayments

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	problematic "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
)

type Implementation struct {
	svc *problematic.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.AcceleratedPaymentsServiceHandler = (*Implementation)(nil)

func NewProblematicContractServiceServer(svc *problematic.Service) *Implementation {
	return &Implementation{svc: svc}
}
