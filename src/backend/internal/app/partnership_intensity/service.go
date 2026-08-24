package partnershipintensity

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	pair "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
)

type Implementation struct {
	svc *pair.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.PartnershipIntensityServiceHandler = (*Implementation)(nil)

func NewCustomerSupplierPairServiceServer(svc *pair.Service) *Implementation {
	return &Implementation{svc: svc}
}
