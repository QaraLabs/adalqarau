package acceleratedpayments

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
//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"
//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"
type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type TelegramService interface {
	NotifyCloseIndicator(ctx context.Context, updateReq common.UpdateRequest) error
}

// ConfigRepository provides access to business configuration.
type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type Repository interface {
	List(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ProblematicContract, error)
	ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.ProblematicContract, error)
	Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error)
	AvailableYears(ctx context.Context) ([]int32, error)
	AvailableTradeMethods(ctx context.Context) ([]string, error)
	DeleteResponseCache(ctx context.Context) error
	Process(ctx context.Context, paymentDays int, sumThreshold float64) (deleted, upserted int64, err error)
	Update(ctx context.Context, request common.UpdateRequest) error
	LastUpdatedAt(ctx context.Context) (*time.Time, error)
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

func NewProblematicContractService(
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
