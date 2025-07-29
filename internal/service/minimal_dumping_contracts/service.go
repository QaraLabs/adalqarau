package minimal_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	ProcessMinimalDumpingContracts(ctx context.Context, threshold float64) error
	GetMinimalDumpingContracts(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) ([]analysis.MinimalDumpingContract, error)
	GetTotalMinimalDumpingContractsCount(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) (int64, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
	UpdateMinimalDumpingContract(ctx context.Context, updateRequest common.UpdateRequest) error
}

//go:generate minimock -i CustomerSupplierRepository -o ./mocks -s "_mock.go"
type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"
type TelegramService interface {
	NotifyCloseIndicator(ctx context.Context, updateReq common.UpdateRequest) error
}

type Service struct {
	repo                 Repository
	customerSupplierRepo CustomerSupplierRepository
	threshold            float64
	telegramService      TelegramService
}

func NewMinimalDumpingContractsService(
	repo Repository,
	customerSupplierRepo CustomerSupplierRepository,
	threshold float64,
	telegramService TelegramService,
) *Service {
	return &Service{
		repo:                 repo,
		customerSupplierRepo: customerSupplierRepo,
		threshold:            threshold,
		telegramService:      telegramService,
	}
}
