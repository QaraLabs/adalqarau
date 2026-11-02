package jointbidders

import (
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	logger *slog.Logger
	svc    *indicator.JointBidders
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.JointBiddersServiceHandler = (*Implementation)(nil)

func NewFrequentCobiddersServiceServer(logger *slog.Logger, svc *indicator.JointBidders) *Implementation {
	return &Implementation{logger: logging.Required(logger), svc: svc}
}
