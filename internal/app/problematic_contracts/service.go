package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
)

type Service interface {
	GetProblematicContracts(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) ([]models.ProblematicContract, int, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
	UpdateProblematicContract(ctx context.Context, updateRequest models.UpdateRequest) error
}

type Implementation struct {
	pb.UnimplementedProblematicContractsServiceServer
	svc Service
}

func NewProblematicContractServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
