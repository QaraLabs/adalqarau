package company_indicators

import (
	"context"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/model/company"
	"github.com/DACA-Project/daca/src/backend/internal/model/company_indicators"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	repocompanyindicators "github.com/DACA-Project/daca/src/backend/internal/repository/company_indicators"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
//go:generate minimock -i CustomerSupplierRepository -o ./mocks -s "_mock.go"

type Repository interface {
	GetCompanyIndicators(
		ctx context.Context,
		bin string,
		year int32,
		indicatorType *pbshared.SortIndicator,
		limit, offset uint64,
	) ([]company_indicators.IndicatorAppearance, error)

	GetCompanyIndicatorsSummary(
		ctx context.Context,
		bin string,
		year int32,
	) (*company_indicators.IndicatorSummary, error)

	SearchCompanies(
		ctx context.Context,
		query string,
		excludedIndicators []pbshared.SortIndicator,
		limit, offset uint64,
	) (*repocompanyindicators.SearchCompaniesResult, error)
	GetLastUpdatedAt(ctx context.Context) (*time.Time, error)
}

type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type Service struct {
	repo                 Repository
	customerSupplierRepo CustomerSupplierRepository
	reportStorage        ReportStorage
}

//go:generate minimock -i ReportStorage -o ./mocks -s "_mock.go"
type ReportStorage interface {
	UploadFile(
		ctx context.Context,
		bucket, key string,
		data []byte,
		contentType string,
	) (string, error)
	GetPermanentFileURL(bucket, key string) (string, error)
	GetBucket() string
}

func NewCompanyIndicatorsService(
	repo Repository,
	customerSupplierRepo CustomerSupplierRepository,
	reportStorage ...ReportStorage,
) *Service {
	var storage ReportStorage
	if len(reportStorage) > 0 {
		storage = reportStorage[0]
	}

	return &Service{
		repo:                 repo,
		customerSupplierRepo: customerSupplierRepo,
		reportStorage:        storage,
	}
}
