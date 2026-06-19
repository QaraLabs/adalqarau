package contract

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	InsertContracts(ctx context.Context, contracts []contract.Contract) error
	GetLastProcessedID(ctx context.Context, entityType string) (int64, error)
	UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error
	GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error)
	UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error
	InsertAct(ctx context.Context, contractID int64, act contract.Act) error
	InsertCompanies(ctx context.Context, companies []company.Company) error
	InsertContractPayment(
		ctx context.Context,
		contractID int64,
		payment contract.Payment,
	) error
	GetAllContractIDs(ctx context.Context) ([]int64, error)
	GetAllRegions(ctx context.Context) ([]common.Region, error)
	GetContracts(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) ([]contract.Contract, int, error)
	GetContractPayments(ctx context.Context) ([]contract.Payment, int, error)
	InsertContractPlan(ctx context.Context, contractID int64, plan contract.Plan) error
	InsertTenderParticipants(
		ctx context.Context,
		participants []contract.TenderParticipant,
	) error

	// WithTx Transaction methods
	WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error
	InsertContractsTx(ctx context.Context, tx pgx.Tx, contracts []contract.Contract) error
	InsertCompaniesTx(ctx context.Context, tx pgx.Tx, companies []company.Company) error
	InsertActsTx(ctx context.Context, tx pgx.Tx, contracts []contract.Contract) error
	InsertContractPaymentsTx(ctx context.Context, tx pgx.Tx, contracts []contract.Contract) error
	InsertContractPlansTx(ctx context.Context, tx pgx.Tx, contracts []contract.Contract) error
	InsertActTx(ctx context.Context, tx pgx.Tx, contractID int64, act contract.Act) error
	InsertContractPaymentTx(
		ctx context.Context,
		tx pgx.Tx,
		contractID int64,
		payment contract.Payment,
	) error
	InsertContractPlanTx(ctx context.Context, tx pgx.Tx, contractID int64, plan contract.Plan) error
	InsertTenderParticipantsTx(
		ctx context.Context,
		tx pgx.Tx,
		participants []contract.TenderParticipant,
	) error
}

//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"
type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type Service struct {
	repo       Repository
	configRepo ConfigRepository
}

func NewContractService(repo Repository, configRepo ConfigRepository) *Service {
	return &Service{
		repo:       repo,
		configRepo: configRepo,
	}
}
