package contractsumincrease

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/indicator"
)

type Implementation struct {
	svc *indicator.ContractSumIncrease
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.ContractSumIncreaseServiceHandler = (*Implementation)(nil)

func NewContractDiffServiceServer(svc *indicator.ContractSumIncrease) *Implementation {
	return &Implementation{svc: svc}
}
