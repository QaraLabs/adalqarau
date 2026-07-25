package minimaldumping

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

type Repository interface {
	List(context.Context, export.GetIndicatorFilter) ([]analysis.MinimalDumpingContract, error)
	ListExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.MinimalDumpingContract, error)
	Count(context.Context, export.GetIndicatorFilter) (int64, error)
	AvailableYears(context.Context) ([]int32, error)
	AvailableTradeMethods(context.Context) ([]string, error)
	DeleteResponseCache(context.Context) error
	Process(context.Context, float64, float64) (int64, int64, error)
	Update(context.Context, common.UpdateRequest) error
	LastUpdatedAt(context.Context) (*time.Time, error)
}

type Service struct {
	repository           Repository
	customerSupplierRepo CustomerSupplierRepository
	configRepo           ConfigRepository
	telegramService      TelegramService
	cache                *cache.Cache
}

func (s *Service) WithRepositoryForExport(repository Repository) *Service {
	clone := *s
	clone.repository = repository
	return &clone
}

func NewMinimalDumpingContractsService(
	repository Repository,
	customerSupplierRepo CustomerSupplierRepository,
	configRepo ConfigRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		repository:           repository,
		customerSupplierRepo: customerSupplierRepo,
		configRepo:           configRepo,
		telegramService:      telegramService,
		cache:                cache,
	}
}
