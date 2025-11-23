package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
//go:generate minimock -i CustomerSupplierRepository -o ./mocks -s "_mock.go"
//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"
type Repository interface {
	FetchContracts(ctx context.Context) ([]analysis.ProblematicContract, error)
	ProcessProblematicContracts(ctx context.Context, contract analysis.ProblematicContract) error
	GetProblematicContracts(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) ([]analysis.ProblematicContract, error)
	GetTotalProblematicContractsCount(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) (int64, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
	UpdateProblematicContract(ctx context.Context, updateRequest common.UpdateRequest) error
}

type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type TelegramService interface {
	NotifyCloseIndicator(ctx context.Context, updateReq common.UpdateRequest) error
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
