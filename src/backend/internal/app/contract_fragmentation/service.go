package contractfragmentation

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	contractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
)

type Implementation struct {
	svc *contractfragmentation.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.ContractFragmentationServiceHandler = (*Implementation)(nil)

func NewContractFragmentationServiceServer(svc *contractfragmentation.Service) *Implementation {
	return &Implementation{svc: svc}
}
