package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	GetContractDiffs(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) ([]models.ContractDiff, error)
	GetTotalContractDiffsCount(ctx context.Context, filter models.GetIndicatorFilter) (int64, error)
	ProcessContractDiffs(ctx context.Context, threshold float64) error
	GetContractDiffByRootID(ctx context.Context, rootContractID int64) (*models.ContractDiff, error)
	GetContractsByRootID(ctx context.Context, rootContractID int64) ([]models.Contract, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
	UpdateContractDiff(ctx context.Context, updateRequest models.UpdateRequest) error
}

type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*models.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*models.Company, error)
}

type TelegramService interface {
	NotifyCloseIndicator(ctx context.Context, updateReq models.UpdateRequest) error
}

type Service struct {
	repo                       Repository
	customerSupplierRepository CustomerSupplierRepository
	telegramService            TelegramService
}

func NewContractDiffService(
	repo Repository,
	customerSupplierRepo CustomerSupplierRepository,
	telegramService TelegramService,
) *Service {
	return &Service{
		repo:                       repo,
		customerSupplierRepository: customerSupplierRepo,
		telegramService:            telegramService,
	}
}
