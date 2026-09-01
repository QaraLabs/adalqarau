package anomalousprices

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
)

type anomalousPricesService interface {
	GetAnomalousPrices(context.Context, anomalousprices.GetParams) ([]anomalousprices.AnomalousPrice, int, error)
	GetAnomalousPriceComparison(context.Context, int64) (anomalousprices.PriceComparison, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

type Implementation struct {
	svc anomalousPricesService
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.AnomalousPricesServiceHandler = (*Implementation)(nil)

func NewAnomalousPricesServiceServer(svc anomalousPricesService) *Implementation {
	return &Implementation{svc: svc}
}
