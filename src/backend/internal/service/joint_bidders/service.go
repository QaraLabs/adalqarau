package jointbidders

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

//go:generate minimock -i CompanyRepository -o ./mocks -s "_mock.go"

type CompanyRepository interface {
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

// Repository reads the groups of joint bidders.
type Repository interface {
	List(context.Context, export.GetIndicatorFilter) ([]analysis.FrequentCobidder, int64, error)
	ListExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.FrequentCobidder, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

// ContractRepository reads the contracts of the tenders a group shared. The
// indicator records which tenders those were, not their contracts.
type ContractRepository interface {
	GetJointBidderContracts(context.Context, []string, int32, *int32, []int32, int32, int32) ([]contract.Contract, int64, error)
}

type Service struct {
	repository  Repository
	contracts   ContractRepository
	companyRepo CompanyRepository
	cache       *cache.Cache
}

func NewService(
	repository Repository,
	contracts ContractRepository,
	companyRepo CompanyRepository,
	cache *cache.Cache,
) *Service {
	return &Service{
		repository:  repository,
		contracts:   contracts,
		companyRepo: companyRepo,
		cache:       cache,
	}
}
