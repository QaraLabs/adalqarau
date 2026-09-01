package contractfragmentation

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
)

type contractFragmentationService interface {
	GetContractFragmentations(context.Context, export.GetIndicatorFilter) ([]analysis.ContractFragmentation, int, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(context.Context) ([]string, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

type Implementation struct {
	svc contractFragmentationService
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.ContractFragmentationServiceHandler = (*Implementation)(nil)

func NewContractFragmentationServiceServer(svc contractFragmentationService) *Implementation {
	return &Implementation{svc: svc}
}
