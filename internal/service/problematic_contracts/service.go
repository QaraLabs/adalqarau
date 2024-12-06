package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	FetchContracts(ctx context.Context) ([]models.ProblematicContract, error)
	InsertProblematicContract(ctx context.Context, contract models.ProblematicContract) error
	FetchProblematicContracts(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ProblematicContract, error)
	GetTotalProblematicContractsCount(ctx context.Context) (int64, error)
	DeleteProblematicContract(ctx context.Context, id int64) error
	FetchProblematicContractsBySupplier(ctx context.Context, supplierBIN string) ([]models.ProblematicContract, error)
	FetchProblematicContractsByCustomer(ctx context.Context, customerBIN string) ([]models.ProblematicContract, error)
	FetchProblematicContractByID(ctx context.Context, id int64) (models.ProblematicContract, error)
	GetAllProblematicContracts(ctx context.Context) ([]models.ProblematicContract, error)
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

func NewProblematicContractService(repo Repository, customerSupplierRepo CustomerSupplierRepository) *Service {
	return &Service{
		repo:                 repo,
		customerSupplierRepo: customerSupplierRepo,
	}
}
