package service

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
//go:generate minimock -i CustomerSupplierRepository -o ./mocks -s "_mock.go"
//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"
//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"
type Repository interface {
	ProcessContractsForPairs(ctx context.Context, threshold float64, minCount int) error
	GetCustomerSupplierPairs(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) ([]analysis.CustomerSupplierPair, error)
	GetTotalCustomerSupplierPairsCount(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) (int64, error)
	GetPartnershipContracts(
		ctx context.Context,
		customerBIN string,
		supplierBIN string,
		year int32,
		regions []int32,
		limit int32,
		offset int32,
	) ([]contract.Contract, int64, error)
	UpdateCustomerSupplierPair(ctx context.Context, updateRequest common.UpdateRequest) error
	GetLastUpdatedAt(ctx context.Context) (*time.Time, error)
}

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

type Service struct {
	repo                 Repository
	customerSupplierRepo CustomerSupplierRepository
	configRepo           ConfigRepository
	telegramService      TelegramService
	cache                *cache.Cache
}

func NewCustomerSupplierPairService(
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
