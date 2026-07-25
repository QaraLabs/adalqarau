package superdumping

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
	GetCompanyByBIN(context.Context, string) (*company.Company, error)
	GetCompaniesByBINs(context.Context, []string) (map[string]*company.Company, error)
}
type TelegramService interface {
	NotifyCloseIndicator(context.Context, common.UpdateRequest) error
}
type ConfigRepository interface {
	GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error)
}
type Repository interface {
	List(context.Context, export.GetIndicatorFilter) ([]analysis.DumpingContract, error)
	ListExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.DumpingContract, error)
	Count(context.Context, export.GetIndicatorFilter) (int64, error)
	AvailableYears(context.Context) ([]int32, error)
	AvailableTradeMethods(context.Context) ([]string, error)
	LastUpdatedAt(context.Context) (*time.Time, error)
	Process(context.Context, float64, float64) error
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
func NewDumpingContractsService(repository Repository, customerSupplierRepo CustomerSupplierRepository, configRepo ConfigRepository, telegramService TelegramService, cache *cache.Cache) *Service {
	return &Service{repository: repository, customerSupplierRepo: customerSupplierRepo, configRepo: configRepo, telegramService: telegramService, cache: cache}
}
