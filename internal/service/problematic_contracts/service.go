package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	FetchContracts(ctx context.Context) ([]models.ProblematicContract, error)
	ProcessProblematicContracts(ctx context.Context, contract models.ProblematicContract) error
	GetProblematicContracts(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) ([]models.ProblematicContract, error)
	GetTotalProblematicContractsCount(
		ctx context.Context,
		filter models.GetIndicatorFilter,
	) (int64, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
	UpdateProblematicContract(ctx context.Context, updateRequest models.UpdateRequest) error
}

type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*models.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*models.Company, error)
}

type TelegramService interface {
	NotifyCloseIndicator(ctx context.Context, updateReq models.UpdateRequest) error
}

type Service struct {
	repo                 Repository
	customerSupplierRepo CustomerSupplierRepository
	telegramService      TelegramService
}

func NewProblematicContractService(
	repo Repository,
	customerSupplierRepo CustomerSupplierRepository,
	telegramService TelegramService,
) *Service {
	return &Service{
		repo:                 repo,
		customerSupplierRepo: customerSupplierRepo,
		telegramService:      telegramService,
	}
}
