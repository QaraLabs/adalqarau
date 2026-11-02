package minimaldumping

import (
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	logger *slog.Logger
	svc    *indicator.Service[analysis.MinimalDumpingContract]
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.MinimalDumpingServiceHandler = (*Implementation)(nil)

func NewMinimalDumpingContractServiceServer(logger *slog.Logger, svc *indicator.Service[analysis.MinimalDumpingContract]) *Implementation {
	return &Implementation{logger: logging.Required(logger), svc: svc}
}
