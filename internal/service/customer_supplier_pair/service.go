package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	ProcessContractsForPairs(ctx context.Context) error
	SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error
	GetCustomerSupplierPairs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplierPair, error)
	GetTotalCustomerSupplierPairsCount(ctx context.Context) (int64, error)
	DeleteCustomerSupplierPair(ctx context.Context, id int64) error
	GetPairsBySupplier(ctx context.Context, supplierBIN string) ([]models.CustomerSupplierPair, error)
	GetPairsByCustomer(ctx context.Context, customerBIN string) ([]models.CustomerSupplierPair, error)
	GetPairByID(ctx context.Context, id int64) (models.CustomerSupplierPair, error)
	GetAllPairs(ctx context.Context) ([]models.CustomerSupplierPair, error)
}

type CustomerSupplierRepository interface {
	GetSupplierByBIN(ctx context.Context, identifier string) (*models.Supplier, error)
	GetCustomerByBIN(ctx context.Context, identifier string) (*models.Customer, error)
	GetSuppliersByBINs(ctx context.Context, bins []string) (map[string]*models.Supplier, error)
	GetCustomersByBINs(ctx context.Context, bins []string) (map[string]*models.Customer, error)
}

type Service struct {
	repo                 Repository
	customerSupplierRepo CustomerSupplierRepository
}

func NewCustomerSupplierPairService(repo Repository, customerSupplierRepo CustomerSupplierRepository) *Service {
	return &Service{
		repo:                 repo,
		customerSupplierRepo: customerSupplierRepo,
	}
}
