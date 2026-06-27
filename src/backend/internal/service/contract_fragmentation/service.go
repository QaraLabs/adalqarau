package contractfragmentation

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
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
	pool                       *pgxpool.Pool
	queries                    *db.Queries
	customerSupplierRepository CustomerSupplierRepository
	configRepo                 ConfigRepository
	telegramService            TelegramService
	cache                      *cache.Cache
}

func NewContractFragmentationService(
	pool *pgxpool.Pool,
	customerSupplierRepo CustomerSupplierRepository,
	configRepo ConfigRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	var queries *db.Queries
	if pool != nil {
		queries = db.New(pool)
	}

	return &Service{
		pool:                       pool,
		queries:                    queries,
		customerSupplierRepository: customerSupplierRepo,
		configRepo:                 configRepo,
		telegramService:            telegramService,
		cache:                      cache,
	}
}
