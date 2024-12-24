package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	ProcessContractsForPairs(ctx context.Context) error
	GetCustomerSupplierPairs(ctx context.Context, filter models.GetIndicatorFilter) ([]models.CustomerSupplierPair, error)
	GetTotalCustomerSupplierPairsCount(ctx context.Context, filter models.GetIndicatorFilter) (int64, error)
	DeleteCustomerSupplierPair(ctx context.Context, id int64) error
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
