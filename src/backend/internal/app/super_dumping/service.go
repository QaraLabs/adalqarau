package superdumping

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
)

type superDumpingService interface {
	GetDumpingContracts(context.Context, export.GetIndicatorFilter) ([]analysis.DumpingContract, int, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(context.Context) ([]string, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

type Implementation struct {
	svc superDumpingService
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.SuperDumpingServiceHandler = (*Implementation)(nil)

func NewDumpingContractServiceServer(svc superDumpingService) *Implementation {
	return &Implementation{svc: svc}
}
