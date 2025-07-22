package minimal_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
)

type Service interface {
	GetMinimalDumpingContracts(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) ([]models.MinimalDumpingContract, int, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
	UpdateMinimalDumpingContract(ctx context.Context, updateRequest models.UpdateRequest) error
}

type Implementation struct {
	pb.UnimplementedMinimalDumpingContractsServiceServer
	svc Service
}

func NewMinimalDumpingContractServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
