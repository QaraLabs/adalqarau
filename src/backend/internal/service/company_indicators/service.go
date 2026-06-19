package companyindicators

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	companyindicatorsstore "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators/store"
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

	GetCompanyRiskSummary(
		ctx context.Context,
		bin string,
		year int32,
	) (*company_indicators.RiskSummary, error)

	SearchCompanies(
		ctx context.Context,
		query string,
		excludedIndicators []pbshared.SortIndicator,
		sortBy int32,
		limit, offset uint64,
	) (*companyindicatorsstore.SearchCompaniesResult, error)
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
	reportCacheRepo      ReportCacheRepository
	reportNotifier       CompanyReportNotifier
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
	FileExists(ctx context.Context, bucket, key string) (bool, error)
	GetBucket() string
}

type ReportCacheRepository interface {
	GetDailyCompanyReport(
		ctx context.Context,
		bin string,
		reportDate time.Time,
		regionsScope string,
		indicatorsScope string,
	) (bucket string, objectKey string, createdAt time.Time, err error)
	UpsertDailyCompanyReport(
		ctx context.Context,
		bin string,
		reportDate time.Time,
		regionsScope string,
		indicatorsScope string,
		bucket string,
		objectKey string,
		createdBy string,
	) error
	ListUserReports(
		ctx context.Context,
		createdBy string,
	) ([]companyindicatorsstore.UserReport, error)
}

type CompanyReportNotifier interface {
	NotifyCompanyReportGenerated(ctx context.Context, username, bin, url string) error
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

	var cacheRepo ReportCacheRepository
	if typedCacheRepo, ok := repo.(ReportCacheRepository); ok {
		cacheRepo = typedCacheRepo
	}

	return &Service{
		repo:                 repo,
		customerSupplierRepo: customerSupplierRepo,
		reportStorage:        storage,
		reportCacheRepo:      cacheRepo,
	}
}

func (s *Service) WithCompanyReportNotifier(notifier CompanyReportNotifier) *Service {
	s.reportNotifier = notifier
	return s
}
