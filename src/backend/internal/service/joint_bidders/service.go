package jointbidders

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

//go:generate minimock -i CompanyRepository -o ./mocks -s "_mock.go"
//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"
//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"

type CompanyRepository interface {
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type TelegramService interface {
	NotifyCloseIndicator(ctx context.Context, updateReq common.UpdateRequest) error
}

type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type Repository interface {
	List(context.Context, export.GetIndicatorFilter) ([]analysis.FrequentCobidder, int64, error)
	ListExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.FrequentCobidder, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
	GetJointBidderContracts(context.Context, []string, int32, []int32, int32, int32) ([]contract.Contract, int64, error)
	Process(context.Context, time.Time) (bool, error)
	Update(context.Context, common.UpdateRequest) error
}

type Service struct {
	repository      Repository
	companyRepo     CompanyRepository
	configRepo      ConfigRepository
	telegramService TelegramService
	cache           *cache.Cache
}

func NewService(
	repository Repository,
	companyRepo CompanyRepository,
	configRepo ConfigRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		repository:      repository,
		companyRepo:     companyRepo,
		configRepo:      configRepo,
		telegramService: telegramService,
		cache:           cache,
	}
}
