package jointbidders

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

//go:generate minimock -i CompanyRepository -o ./mocks -s "_mock.go"
//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"
//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"

// CompanyRepository provides company data enrichment.
type CompanyRepository interface {
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

// TelegramService handles notifications.
type TelegramService interface {
	NotifyCloseIndicator(ctx context.Context, updateReq common.UpdateRequest) error
}

// ConfigRepository provides access to business configuration.
type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

// Service provides business logic for frequent co-bidders indicator.
type Service struct {
	queries         *db.Queries
	companyRepo     CompanyRepository
	configRepo      ConfigRepository
	telegramService TelegramService
	cache           *cache.Cache
}

// NewService creates a new frequent co-bidders service.
func NewService(
	queries *db.Queries,
	companyRepo CompanyRepository,
	configRepo ConfigRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		queries:         queries,
		companyRepo:     companyRepo,
		configRepo:      configRepo,
		telegramService: telegramService,
		cache:           cache,
	}
}
