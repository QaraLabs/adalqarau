package service

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	ProcessContractsForPairs(ctx context.Context) error
	SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error
	GetCommonPairs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplierPair, error)
	GetTotalCommonPairsCount(ctx context.Context) (int64, error)
	DeleteCustomerSupplierPair(ctx context.Context, id int64) error
	GetPairsBySupplier(ctx context.Context, supplierBIN string) ([]models.CustomerSupplierPair, error)
	GetPairsByCustomer(ctx context.Context, customerBIN string) ([]models.CustomerSupplierPair, error)
	GetPairByID(ctx context.Context, id int64) (models.CustomerSupplierPair, error)
	GetAllPairs(ctx context.Context) ([]models.CustomerSupplierPair, error)
}

type Service struct {
	repo Repository
}

func NewCustomerSupplierPairService(repo Repository) *Service {
	return &Service{repo: repo}
}
