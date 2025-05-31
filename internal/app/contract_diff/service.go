package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	GetContractDiffs(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) ([]models.ContractDiff, int, error)
	GetContractDiffsByRootContractID(
		ctx context.Context,
		rootContractID int64,
	) (*models.ContractDiff, []models.Contract, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
	UpdateContractDiff(ctx context.Context, updateRequest models.UpdateRequest) error
}

type Implementation struct {
	pb.UnimplementedContractDiffServiceServer
	svc Service
}

func NewContractDiffServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
