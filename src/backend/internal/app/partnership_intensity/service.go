package partnershipintensity

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	svc *indicator.PartnershipIntensity
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.PartnershipIntensityServiceHandler = (*Implementation)(nil)

func NewCustomerSupplierPairServiceServer(svc *indicator.PartnershipIntensity) *Implementation {
	return &Implementation{svc: svc}
}
