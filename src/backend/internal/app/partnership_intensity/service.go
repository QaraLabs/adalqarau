package partnershipintensity

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
)

type partnershipService interface {
	GetAvailableYears(context.Context) ([]int32, error)
	GetCustomerSupplierPairs(context.Context, export.GetIndicatorFilter) ([]analysis.CustomerSupplierPair, int, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
	GetPartnershipContracts(context.Context, string, string, int32, []int32, int32, int32) ([]contract.Contract, int64, error)
}

type Implementation struct {
	svc partnershipService
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.PartnershipIntensityServiceHandler = (*Implementation)(nil)

func NewCustomerSupplierPairServiceServer(svc partnershipService) *Implementation {
	return &Implementation{svc: svc}
}
