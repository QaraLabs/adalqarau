package minimal_dumping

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
	ProcessMinimalDumpingContracts(
		ctx context.Context,
		percentageThreshold, sumThreshold float64,
	) error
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
	repo                 Repository
	customerSupplierRepo CustomerSupplierRepository
	configRepo           ConfigRepository
	telegramService      TelegramService
	cache                *cache.Cache
}

func NewMinimalDumpingContractsService(
	repo Repository,
	customerSupplierRepo CustomerSupplierRepository,
	configRepo ConfigRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		repo:                 repo,
		customerSupplierRepo: customerSupplierRepo,
		configRepo:           configRepo,
		telegramService:      telegramService,
		cache:                cache,
	}
}
