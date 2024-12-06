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

type Service struct {
	repo Repository
}

func NewContractService(repo Repository) *Service {
	return &Service{repo: repo}
}
