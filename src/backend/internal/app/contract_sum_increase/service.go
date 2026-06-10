package contractsumincrease

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1/contract_sum_increasev1connect"
	contract_sum_increase "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
)

type Implementation struct {
	svc *contract_sum_increase.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ contract_sum_increasev1connect.ContractSumIncreaseServiceHandler = (*Implementation)(nil)

func NewContractDiffServiceServer(svc *contract_sum_increase.Service) *Implementation {
	return &Implementation{svc: svc}
}
