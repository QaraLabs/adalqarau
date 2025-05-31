package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	InsertContracts(ctx context.Context, contracts []models.Contract) error
	GetLastProcessedID(ctx context.Context, entityType string) (int64, error)
	UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error
	InsertAct(ctx context.Context, contractID int64, act models.Act) error
	InsertCompanies(ctx context.Context, companies []models.Company) error
	InsertContractPayment(
		ctx context.Context,
		contractID int64,
		payment models.ContractPayment,
	) error
	GetAllContractIDs(ctx context.Context) ([]int64, error)
	GetAllRegions(ctx context.Context) ([]models.Region, error)
	GetContracts(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) ([]models.Contract, int, error)
	GetContractPayments(ctx context.Context) ([]models.ContractPayment, int, error)
	InsertContractPlan(ctx context.Context, contractID int64, plan models.Plan) error
}

type Service struct {
	repo Repository
}

func NewContractService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
