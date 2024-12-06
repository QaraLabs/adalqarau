package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	InsertContracts(ctx context.Context, contracts []models.Contract) error
	FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ContractDiff, error)
	GetAllContractDiffs(ctx context.Context) ([]models.ContractDiff, error)
	GetTotalContractDiffsCount(ctx context.Context) (int64, error)
	CalculateAndStoreContractDiffs(ctx context.Context, threshold float64) error
	DeleteContractDiff(ctx context.Context, id int64) error
	GetLastProcessedID(ctx context.Context, entityType string) (int64, error)
	UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error
	InsertAct(ctx context.Context, contractID int64, act models.Act) error
	InsertSuppliers(ctx context.Context, suppliers []models.Supplier) error
	InsertCustomers(ctx context.Context, customers []models.Customer) error
	InsertContractPayment(ctx context.Context, contractID int64, payment models.ContractPayment) error
	FetchContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error)
	FetchContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error)
	ListSuppliersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.SupplierSummary, int64, error)
	ListCustomersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSummary, int64, error)
	GetContractDiffByID(ctx context.Context, id int64) (models.ContractDiff, error)
	GetContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error)
	GetContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error)
	ListCustomersSuppliersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplier, int64, error)
	GetAllContractIDs(ctx context.Context) ([]int64, error)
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

func NewContractService(repo Repository, customerSupplierRepo CustomerSupplierRepository) *Service {
	return &Service{
		repo:                       repo,
		customerSupplierRepository: customerSupplierRepo,
	}
}
