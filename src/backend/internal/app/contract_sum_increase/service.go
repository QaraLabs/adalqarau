package contractsumincrease

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
)

type contractSumIncreaseService interface {
	GetContractDiffs(context.Context, export.GetIndicatorFilter) ([]analysis.ContractDiff, int, error)
	GetContractDiffsByRootContractID(context.Context, int64) (*analysis.ContractDiff, []contract.Contract, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(context.Context) ([]string, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

type Implementation struct {
	svc contractSumIncreaseService
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.ContractSumIncreaseServiceHandler = (*Implementation)(nil)

func NewContractDiffServiceServer(svc contractSumIncreaseService) *Implementation {
	return &Implementation{svc: svc}
}
