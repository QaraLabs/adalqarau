package contractfragmentation

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

type Repository interface {
	List(context.Context, export.GetIndicatorFilter) ([]analysis.ContractFragmentation, error)
	ListExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.ContractFragmentation, error)
	Count(context.Context, export.GetIndicatorFilter) (int64, error)
	Contracts(context.Context, []int64, float64, float64) (map[int64][]analysis.ContractFragmentationContract, error)
	AvailableYears(context.Context) ([]int32, error)
	AvailableTradeMethods(context.Context) ([]string, error)
	LastUpdatedAt(context.Context) (*time.Time, error)
}

//go:generate minimock -i CustomerSupplierRepository -o ./mocks -s "_mock.go"
type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type Service struct {
	repository                 Repository
	customerSupplierRepository CustomerSupplierRepository
	cache                      *cache.Cache
}

func NewContractFragmentationService(
	repository Repository,
	customerSupplierRepo CustomerSupplierRepository,

	cache *cache.Cache,
) *Service {
	return &Service{
		repository:                 repository,
		customerSupplierRepository: customerSupplierRepo,
		cache:                      cache,
	}
}
