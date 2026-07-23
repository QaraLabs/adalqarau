package contractsumincrease

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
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

type Service struct {
	queries                    Queries
	customerSupplierRepository CustomerSupplierRepository
	configRepo                 ConfigRepository
	telegramService            TelegramService
	cache                      *cache.Cache
}

func (s *Service) WithQueriesForExport(queries Queries) *Service {
	clone := *s
	clone.queries = queries
	return &clone
}

func NewContractDiffService(
	queries Queries,
	customerSupplierRepo CustomerSupplierRepository,
	configRepo ConfigRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		queries:                    queries,
		customerSupplierRepository: customerSupplierRepo,
		configRepo:                 configRepo,
		telegramService:            telegramService,
		cache:                      cache,
	}
}
