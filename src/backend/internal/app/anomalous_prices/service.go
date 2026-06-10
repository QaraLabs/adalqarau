package anomalousprices

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/anomalous_prices/v1/anomalous_pricesv1connect"
	anomalous_prices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
)

type Implementation struct {
	svc *anomalous_prices.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ anomalous_pricesv1connect.AnomalousPricesServiceHandler = (*Implementation)(nil)

func NewAnomalousPricesServiceServer(svc *anomalous_prices.Service) *Implementation {
	return &Implementation{svc: svc}
}
