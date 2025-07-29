package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/model/export"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	InsertContracts(ctx context.Context, contracts []contract.Contract) error
	GetLastProcessedID(ctx context.Context, entityType string) (int64, error)
	UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error
	InsertAct(ctx context.Context, contractID int64, act contract.Act) error
	InsertCompanies(ctx context.Context, companies []company.Company) error
	InsertContractPayment(
		ctx context.Context,
		contractID int64,
		payment contract.ContractPayment,
	) error
	GetAllContractIDs(ctx context.Context) ([]int64, error)
	GetAllRegions(ctx context.Context) ([]common.Region, error)
	GetContracts(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) ([]contract.Contract, int, error)
	GetContractPayments(ctx context.Context) ([]contract.ContractPayment, int, error)
	InsertContractPlan(ctx context.Context, contractID int64, plan contract.Plan) error
}

type Service struct {
	repo Repository
}

func NewContractService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
