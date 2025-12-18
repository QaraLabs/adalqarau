package anomalous_prices

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
	anomalouspricesrepo "github.com/DACA-Project/daca-api/internal/repository/anomalous_prices"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	anomalouspricesservice "github.com/DACA-Project/daca-api/internal/service/anomalous_prices"
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

type Implementation struct {
	pb.UnimplementedAnomalousPricesServiceServer
	svc *anomalouspricesservice.Service
}

func NewAnomalousPricesServiceServer(pool database.DBPool) *Implementation {
	repo := anomalouspricesrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	svc := anomalouspricesservice.NewService(repo, configRepo)

	return &Implementation{svc: svc}
}
