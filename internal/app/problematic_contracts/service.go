package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	GetProblematicContracts(ctx context.Context, filter models.GetIndicatorFilter) ([]models.ProblematicContract, int, error)
	DeleteProblematicContract(ctx context.Context, id int64) error
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
}

type Implementation struct {
	pb.UnimplementedProblematicContractServiceServer
	svc Service
}

func NewProblematicContractServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
