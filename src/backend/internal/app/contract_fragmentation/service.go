package contractfragmentation

import (
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	logger *slog.Logger
	svc    *indicator.Service[analysis.ContractFragmentation]
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.ContractFragmentationServiceHandler = (*Implementation)(nil)

func NewContractFragmentationServiceServer(logger *slog.Logger, svc *indicator.Service[analysis.ContractFragmentation]) *Implementation {
	return &Implementation{logger: logging.Required(logger), svc: svc}
}
