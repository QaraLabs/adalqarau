package minimaldumping

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

//go:generate minimock -i CustomerSupplierRepository -o ./mocks -s "_mock.go"
type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type Repository interface {
	List(context.Context, export.GetIndicatorFilter) ([]analysis.MinimalDumpingContract, error)
	ListExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.MinimalDumpingContract, error)
	Count(context.Context, export.GetIndicatorFilter) (int64, error)
	AvailableYears(context.Context) ([]int32, error)
	AvailableTradeMethods(context.Context) ([]string, error)
	LastUpdatedAt(context.Context) (*time.Time, error)
}

type Service struct {
	repository           Repository
	customerSupplierRepo CustomerSupplierRepository
	cache                *cache.Cache
}

func NewMinimalDumpingContractsService(
	repository Repository,
	customerSupplierRepo CustomerSupplierRepository,

	cache *cache.Cache,
) *Service {
	return &Service{
		repository:           repository,
		customerSupplierRepo: customerSupplierRepo,
		cache:                cache,
	}
}
