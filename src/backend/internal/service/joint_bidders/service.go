package joint_bidders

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
//go:generate minimock -i CompanyRepository -o ./mocks -s "_mock.go"
//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"
//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"

// Repository defines the data access methods for frequent co-bidders.
type Repository interface {
	GetFrequentCobidders(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) ([]analysis.FrequentCobidder, error)
	GetTotalCount(
		ctx context.Context,
		filter export.GetIndicatorFilter,
	) (int64, error)
	GetJointBidderContracts(
		ctx context.Context,
		bins []string,
		year int32,
		regions []int32,
		limit int32,
		offset int32,
	) ([]contract.Contract, int64, error)
	GetAvailableYears(ctx context.Context) ([]int32, error)
	UpdateFrequentCobidder(ctx context.Context, updateRequest common.UpdateRequest) error
	// ProcessFrequentCobidders processes pairs of suppliers.
	ProcessFrequentCobidders(ctx context.Context, threshold float64) error
	// ProcessFrequentCobidders3 processes triples of suppliers.
	ProcessFrequentCobidders3(ctx context.Context, threshold float64) error
	GetLastUpdatedAt(ctx context.Context) (*time.Time, error)
}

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
	repo            Repository
	companyRepo     CompanyRepository
	configRepo      ConfigRepository
	telegramService TelegramService
	cache           *cache.Cache
}

// NewService creates a new frequent co-bidders service.
func NewService(
	repo Repository,
	companyRepo CompanyRepository,
	configRepo ConfigRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		repo:            repo,
		companyRepo:     companyRepo,
		configRepo:      configRepo,
		telegramService: telegramService,
		cache:           cache,
	}
}
