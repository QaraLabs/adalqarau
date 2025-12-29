package anomalous_prices

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
	"github.com/DACA-Project/daca-api/internal/service/anomalous_prices"
)

type Implementation struct {
	pb.UnimplementedAnomalousPricesServiceServer
	svc *anomalous_prices.Service
}

func NewAnomalousPricesServiceServer(svc *anomalous_prices.Service) *Implementation {
	return &Implementation{svc: svc}
}
