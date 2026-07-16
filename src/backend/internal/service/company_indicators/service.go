package companyindicators

import (
	"context"
	"sync"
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
	summaryCacheMu       sync.RWMutex
	companyByBINCache    map[string]cachedCompanyInfo
	lastUpdatedCache     cachedLastUpdated
}

type cachedCompanyInfo struct {
	company   *company.Company
	expiresAt time.Time
}

type cachedLastUpdated struct {
	value     *time.Time
	expiresAt time.Time
}

const summarySupportCacheTTL = 2 * time.Minute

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

type adminGatedIndicatorAccessRepository interface {
	AccessibleAdminGatedIndicators(
		ctx context.Context,
	) (map[pbshared.SortIndicator]bool, error)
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
	TrackE2EObject(ctx context.Context, bucket, objectKey string) error
	MarkE2EObjectUploaded(ctx context.Context, bucket, objectKey string) error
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
		companyByBINCache:    make(map[string]cachedCompanyInfo),
	}
}

func (s *Service) WithCompanyReportNotifier(notifier CompanyReportNotifier) *Service {
	s.reportNotifier = notifier
	return s
}

func (s *Service) cacheCompanyInfo(item company_indicators.CompanyWithIndicatorCounts) {
	if item.BIN == "" {
		return
	}

	s.summaryCacheMu.Lock()
	if s.companyByBINCache == nil {
		s.companyByBINCache = make(map[string]cachedCompanyInfo)
	}
	s.companyByBINCache[item.BIN] = cachedCompanyInfo{
		company: &company.Company{
			PID:        item.PID,
			BIN:        item.BIN,
			NameRu:     item.NameRu,
			FullNameRu: item.FullNameRu,
			NameKk:     item.NameKk,
			FullNameKk: item.FullNameKk,
		},
		expiresAt: time.Now().Add(summarySupportCacheTTL),
	}
	s.summaryCacheMu.Unlock()
}

func (s *Service) cachedCompanyInfo(bin string) (*company.Company, bool) {
	s.summaryCacheMu.RLock()
	cached, ok := s.companyByBINCache[bin]
	s.summaryCacheMu.RUnlock()
	if !ok || time.Now().After(cached.expiresAt) {
		return nil, false
	}
	return cached.company, true
}

func (s *Service) cacheLastUpdated(value *time.Time) {
	s.summaryCacheMu.Lock()
	s.lastUpdatedCache = cachedLastUpdated{
		value:     value,
		expiresAt: time.Now().Add(summarySupportCacheTTL),
	}
	s.summaryCacheMu.Unlock()
}

func (s *Service) cachedLastUpdated() (*time.Time, bool) {
	s.summaryCacheMu.RLock()
	cached := s.lastUpdatedCache
	s.summaryCacheMu.RUnlock()
	if time.Now().After(cached.expiresAt) {
		return nil, false
	}
	return cached.value, true
}
