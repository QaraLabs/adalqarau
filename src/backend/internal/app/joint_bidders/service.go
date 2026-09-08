package jointbidders

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
)

type jointBiddersService interface {
	GetAvailableYears(context.Context) ([]int32, error)
	GetFrequentCobidders(context.Context, export.GetIndicatorFilter) ([]analysis.FrequentCobidder, int, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
	GetJointBidderContracts(context.Context, []string, int32, *int32, []int32, int32, int32) ([]contract.Contract, int64, error)
}

type Implementation struct {
	svc jointBiddersService
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.JointBiddersServiceHandler = (*Implementation)(nil)

func NewFrequentCobiddersServiceServer(svc jointBiddersService) *Implementation {
	return &Implementation{svc: svc}
}
