package dumping_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/dumping_contract"
	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	GetDumpingContracts(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) ([]models.DumpingContract, int, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
	UpdateDumpingContract(ctx context.Context, updateRequest models.UpdateRequest) error
}

type Implementation struct {
	pb.UnimplementedDumpingContractServiceServer
	svc Service
}

func NewDumpingContractServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
