package partnership_intensity

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1/partnership_intensityv1connect"
	pair "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
)

type Implementation struct {
	svc *pair.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ partnership_intensityv1connect.PartnershipIntensityServiceHandler = (*Implementation)(nil)

func NewCustomerSupplierPairServiceServer(svc *pair.Service) *Implementation {
	return &Implementation{svc: svc}
}
