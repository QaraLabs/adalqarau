package contractsumincrease

import (
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	logger *slog.Logger
	svc    *indicator.ContractSumIncrease
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.ContractSumIncreaseServiceHandler = (*Implementation)(nil)

func NewContractDiffServiceServer(logger *slog.Logger, svc *indicator.ContractSumIncrease) *Implementation {
	return &Implementation{logger: logging.Required(logger), svc: svc}
}
