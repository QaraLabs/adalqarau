package minimaldumping

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
)

type minimalDumpingService interface {
	GetMinimalDumpingContracts(context.Context, export.GetIndicatorFilter) ([]analysis.MinimalDumpingContract, int, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(context.Context) ([]string, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

type Implementation struct {
	svc minimalDumpingService
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.MinimalDumpingServiceHandler = (*Implementation)(nil)

func NewMinimalDumpingContractServiceServer(svc minimalDumpingService) *Implementation {
	return &Implementation{svc: svc}
}
