package acceleratedpayments

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
)

type acceleratedPaymentsService interface {
	GetProblematicContracts(context.Context, export.GetIndicatorFilter) ([]analysis.ProblematicContract, int, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(context.Context) ([]string, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

type Implementation struct {
	svc acceleratedPaymentsService
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.AcceleratedPaymentsServiceHandler = (*Implementation)(nil)

func NewProblematicContractServiceServer(svc acceleratedPaymentsService) *Implementation {
	return &Implementation{svc: svc}
}
