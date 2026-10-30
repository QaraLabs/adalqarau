package service

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

//go:generate minimock -i CustomerSupplierRepository -o ./mocks -s "_mock.go"
type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type Repository interface {
	List(context.Context, export.GetIndicatorFilter) ([]analysis.CustomerSupplierPair, int64, error)
	ListExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]analysis.CustomerSupplierPair, error)
	GetAvailableYears(context.Context) ([]int32, error)
	GetPartnershipContracts(context.Context, string, string, int32, []int32, int32, int32) ([]contract.Contract, int64, error)
	GetLastUpdatedAt(context.Context) (*time.Time, error)
}

type Service struct {
	repository           Repository
	customerSupplierRepo CustomerSupplierRepository
	cache                *cache.Cache
}

func NewCustomerSupplierPairService(repository Repository, customerSupplierRepo CustomerSupplierRepository, cache *cache.Cache) *Service {
	return &Service{repository: repository, customerSupplierRepo: customerSupplierRepo, cache: cache}
}
