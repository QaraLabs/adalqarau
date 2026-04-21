package accelerated_payments

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/accelerated_payments/v1/accelerated_paymentsv1connect"
	problematic "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
)

type Implementation struct {
	svc *problematic.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ accelerated_paymentsv1connect.AcceleratedPaymentsServiceHandler = (*Implementation)(nil)

func NewProblematicContractServiceServer(svc *problematic.Service) *Implementation {
	return &Implementation{svc: svc}
}
