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

//go:generate minimock -i CustomerSupplierRepository -o ./mocks -s "_mock.go"
//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"
//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"
type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type TelegramService interface {
	NotifyCloseIndicator(context.Context, common.UpdateRequest) error
}
type ConfigRepository interface {
	GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error)
}

type Repository interface {
	List(context.Context, export.GetIndicatorFilter) ([]analysis.CustomerSupplierPair, int64, error)
	ListExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.CustomerSupplierPair, error)
	GetPartnershipContracts(context.Context, string, string, int32, []int32, int32, int32) ([]contract.Contract, int64, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
	Process(context.Context, float64, int) error
	DeleteResponseCache(context.Context) error
	Update(context.Context, common.UpdateRequest) error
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

func NewCustomerSupplierPairService(repository Repository, customerSupplierRepo CustomerSupplierRepository, configRepo ConfigRepository, telegramService TelegramService, cache *cache.Cache) *Service {
	return &Service{repository: repository, customerSupplierRepo: customerSupplierRepo, configRepo: configRepo, telegramService: telegramService, cache: cache}
}
