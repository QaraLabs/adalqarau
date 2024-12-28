package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository interface {
	InsertContracts(ctx context.Context, contracts []models.Contract) error
	GetLastProcessedID(ctx context.Context, entityType string) (int64, error)
	UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error
	InsertAct(ctx context.Context, contractID int64, act models.Act) error
	InsertSuppliers(ctx context.Context, suppliers []models.Supplier) error
	InsertCustomers(ctx context.Context, customers []models.Customer) error
	InsertContractPayment(ctx context.Context, contractID int64, payment models.ContractPayment) error
	GetAllContractIDs(ctx context.Context) ([]int64, error)
	GetRegionIDsByAddresses(ctx context.Context, addresses []string) (map[string]int64, error)
	InsertRegions(ctx context.Context, regions []string) error
}

type Service struct {
	repo Repository
}

func NewContractService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
