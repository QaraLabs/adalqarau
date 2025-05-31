package dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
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
	pb.UnimplementedDumpingContractsServiceServer
	svc Service
}

func NewDumpingContractServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
