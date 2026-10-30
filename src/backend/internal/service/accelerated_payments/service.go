package acceleratedpayments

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

// ConfigRepository provides access to business configuration.
type Repository interface {
	List(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ProblematicContract, error)
	ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.ProblematicContract, error)
	Count(ctx context.Context, filter export.GetIndicatorFilter) (int64, error)
	AvailableYears(ctx context.Context) ([]int32, error)
	AvailableTradeMethods(ctx context.Context) ([]string, error)
	LastUpdatedAt(ctx context.Context) (*time.Time, error)
}

type Service struct {
	repository           Repository
	customerSupplierRepo CustomerSupplierRepository
	cache                *cache.Cache
}

func NewProblematicContractService(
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
