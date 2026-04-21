package contract_fragmentation

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_fragmentation/v1/contract_fragmentationv1connect"
	contractfragmentation "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
)

type Implementation struct {
	svc *contractfragmentation.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ contract_fragmentationv1connect.ContractFragmentationServiceHandler = (*Implementation)(nil)

func NewContractFragmentationServiceServer(svc *contractfragmentation.Service) *Implementation {
	return &Implementation{svc: svc}
}
