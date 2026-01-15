package direct_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
)

type Repository interface {
	GetLastProcessedID(ctx context.Context, entityType string) (int64, error)
	UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error
	GetAllRegions(ctx context.Context) ([]common.Region, error)
	GetExistingContractIDs(ctx context.Context, ids []int64) (map[int64]struct{}, error)
	WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error
	InsertDirectContractsTx(ctx context.Context, tx pgx.Tx, contracts []contract.Contract) error
	InsertCompaniesTx(ctx context.Context, tx pgx.Tx, companies []company.Company) error
	InsertActTx(ctx context.Context, tx pgx.Tx, contractID int64, act contract.Act) error
	InsertContractPaymentTx(
		ctx context.Context,
		tx pgx.Tx,
		contractID int64,
		payment contract.Payment,
	) error
	InsertContractPlanTx(ctx context.Context, tx pgx.Tx, contractID int64, plan contract.Plan) error
}

type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type Service struct {
	repo       Repository
	configRepo ConfigRepository
}

func NewDirectContractsService(repo Repository, configRepo ConfigRepository) *Service {
	return &Service{
		repo:       repo,
		configRepo: configRepo,
	}
}
