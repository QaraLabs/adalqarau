package anomalousprices

import (
	"context"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
)

type anomalousPricesService interface {
	GetAnomalousPrices(context.Context, anomalousprices.GetParams) ([]anomalousprices.AnomalousPrice, int64, error)
	GetAnomalousPriceComparison(context.Context, int64) (anomalousprices.PriceComparison, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

type Implementation struct {
	logger *slog.Logger
	svc    anomalousPricesService
}

// Ensure Implementation implements the Connect handler interface.
var _ indicatorsv1connect.AnomalousPricesServiceHandler = (*Implementation)(nil)

func NewAnomalousPricesServiceServer(logger *slog.Logger, svc anomalousPricesService) *Implementation {
	return &Implementation{logger: logging.Required(logger), svc: svc}
}
