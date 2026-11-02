package partnershipintensity

import (
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	logger *slog.Logger
	svc    *indicator.PartnershipIntensity
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.PartnershipIntensityServiceHandler = (*Implementation)(nil)

func NewCustomerSupplierPairServiceServer(logger *slog.Logger, svc *indicator.PartnershipIntensity) *Implementation {
	return &Implementation{logger: logging.Required(logger), svc: svc}
}
