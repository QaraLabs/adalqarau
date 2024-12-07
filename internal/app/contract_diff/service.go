package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ContractDiff, int, error)
	GetAllContractDiffs(ctx context.Context) ([]models.ContractDiff, error)
	DeleteContractDiff(ctx context.Context, id int64) error
	GetContractDiffByID(ctx context.Context, id int64) (models.ContractDiff, error)
	GetContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error)
	GetContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error)
}

type Implementation struct {
	pb.UnimplementedContractDiffServiceServer
	svc Service
}

func NewContractDiffServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
