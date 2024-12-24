package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	GetContractDiffs(ctx context.Context, filter models.GetIndicatorFilter) ([]models.ContractDiff, error)
	GetTotalContractDiffsCount(ctx context.Context, filter models.GetIndicatorFilter) (int64, error)
	ProcessContractDiffs(ctx context.Context, threshold float64) error
	DeleteContractDiff(ctx context.Context, id int64) error
	GetContractDiffByRootId(ctx context.Context, rootContractId int64) (*models.ContractDiff, error)
	GetContractsByRootId(ctx context.Context, rootContractId int64) ([]models.Contract, error)
}

type CustomerSupplierRepository interface {
	GetSupplierByBIN(ctx context.Context, identifier string) (*models.Supplier, error)
	GetCustomerByBIN(ctx context.Context, identifier string) (*models.Customer, error)
	GetSuppliersByBINs(ctx context.Context, bins []string) (map[string]*models.Supplier, error)
	GetCustomersByBINs(ctx context.Context, bins []string) (map[string]*models.Customer, error)
}

type Service struct {
	repo                       Repository
	customerSupplierRepository CustomerSupplierRepository
}

func NewContractDiffService(repo Repository, customerSupplierRepo CustomerSupplierRepository) *Service {
	return &Service{
		repo:                       repo,
		customerSupplierRepository: customerSupplierRepo,
	}
}
