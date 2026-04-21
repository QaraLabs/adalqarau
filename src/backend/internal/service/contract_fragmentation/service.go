package contract_fragmentation

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	GetContractFragmentations(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) ([]analysis.ContractFragmentation, error)
	GetTotalContractFragmentationsCount(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) (int64, error)
	GetContractFragmentationContracts(
		ctx context.Context,
		ids []int64,
		minSum, maxSum float64,
	) (map[int64][]analysis.ContractFragmentationContract, error)
	ProcessContractFragmentations(
		ctx context.Context,
		monthRange int,
		minSum float64,
		maxSum float64,
	) error
	GetAvailableYears(ctx context.Context) ([]int32, error)
	GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
	UpdateContractFragmentation(ctx context.Context, updateRequest common.UpdateRequest) error
	GetLastProcessedID(ctx context.Context, entityType string) (int64, error)
	UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error
	GetMaxContractID(ctx context.Context) (int64, error)
	GetLastUpdatedAt(ctx context.Context) (*time.Time, error)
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

//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"
type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type Service struct {
	repo                       Repository
	customerSupplierRepository CustomerSupplierRepository
	configRepo                 ConfigRepository
	telegramService            TelegramService
	cache                      *cache.Cache
}

func NewContractFragmentationService(
	repo Repository,
	customerSupplierRepo CustomerSupplierRepository,
	configRepo ConfigRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		repo:                       repo,
		customerSupplierRepository: customerSupplierRepo,
		configRepo:                 configRepo,
		telegramService:            telegramService,
		cache:                      cache,
	}
}
