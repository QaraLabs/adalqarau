package superdumping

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
	GetCompanyByBIN(context.Context, string) (*company.Company, error)
	GetCompaniesByBINs(context.Context, []string) (map[string]*company.Company, error)
}
type Repository interface {
	List(context.Context, export.GetIndicatorFilter) ([]analysis.DumpingContract, error)
	ListExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.DumpingContract, error)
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

func NewDumpingContractsService(repository Repository, customerSupplierRepo CustomerSupplierRepository, cache *cache.Cache) *Service {
	return &Service{repository: repository, customerSupplierRepo: customerSupplierRepo, cache: cache}
}
