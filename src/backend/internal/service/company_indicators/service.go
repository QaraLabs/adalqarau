package companyindicators

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
)

// Repository reads the indicators of a company and the company search.
type Repository interface {
	GetCompanyIndicators(
		ctx context.Context,
		bin string,
		year int32,
		indicatorType *company_indicators.IndicatorType,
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
		excludedIndicators []company_indicators.IndicatorType,
		sortBy company_indicators.CompanySearchSort,
		minimumSignalCount int32,
		limit, offset uint64,
	) (*company_indicators.SearchCompaniesResult, error)
	GetLastUpdatedAt(ctx context.Context) (*time.Time, error)
	ListFilterYears(ctx context.Context) ([]int32, error)
}

type CustomerSupplierRepository interface {
	GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error)
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type RNURepository interface {
	ListCompany(context.Context, string, []int32, bool) ([]rnu.Entry, error)
}

type Service struct {
	logger               *slog.Logger
	repo                 Repository
	customerSupplierRepo CustomerSupplierRepository
	rnuRepo              RNURepository
	reportStorage        ReportStorage
	reportRenderer       CompanyReportRenderer
	reportCacheRepo      ReportCacheRepository
	reportNotifier       CompanyReportNotifier
	summaryCacheMu       sync.RWMutex
	companyByBINCache    map[string]cachedCompanyInfo
	lastUpdatedCache     cachedLastUpdated
	now                  func() time.Time
}

func (s *Service) ListFilterYears(ctx context.Context) ([]int32, error) {
	return s.repo.ListFilterYears(ctx)
}

type cachedCompanyInfo struct {
	company   *company.Company
	expiresAt time.Time
}

type cachedLastUpdated struct {
	value     *time.Time
	expiresAt time.Time
}

const (
	summarySupportCacheTTL      = 2 * time.Minute
	maxCompanyByBINCacheEntries = 4096
)
const CompanyReportDownloadURLTTL = 24 * time.Hour

type ReportStorage interface {
	UploadFile(
		ctx context.Context,
		bucket, key string,
		data []byte,
		contentType string,
	) (string, error)
	PresignFileDownload(ctx context.Context, bucket, key string, expires time.Duration) (string, error)
	FileExists(ctx context.Context, bucket, key string) (bool, error)
	DeleteFile(ctx context.Context, bucket, key string) error
	GetBucket() string
}

type ReportCacheRepository interface {
	AddCompanyReportRequester(ctx context.Context, bucket, objectKey, requestedBy string) error
	GetDailyCompanyReport(
		ctx context.Context,
		bin string,
		reportDate time.Time,
		regionsScope string,
		indicatorsScope string,
	) (bucket string, objectKey string, createdAt time.Time, err error)
	// PublishDailyCompanyReport reports false when another file already is the
	// report of the day and is not missingObjectKey.
	PublishDailyCompanyReport(
		ctx context.Context,
		bin string,
		reportDate time.Time,
		regionsScope string,
		indicatorsScope string,
		bucket string,
		objectKey string,
		createdBy string,
		missingObjectKey string,
	) (published bool, err error)
	ListUserReports(
		ctx context.Context,
		createdBy string,
	) ([]company_indicators.UserReport, error)
}

type CompanyReportNotifier interface {
	NotifyCompanyReportGenerated(ctx context.Context, username, bin, url string) error
}

// NoopCompanyReportNotifier explicitly disables optional report notifications.
type NoopCompanyReportNotifier struct{}

func (NoopCompanyReportNotifier) NotifyCompanyReportGenerated(context.Context, string, string, string) error {
	return nil
}

// CompanyReportRenderer converts report data into a document. The service owns
// this port; document-format dependencies belong to an outbound adapter.
type CompanyReportRenderer interface {
	RenderCompanyReport(CompanyReportDocument) ([]byte, error)
}

type ServiceDependencies struct {
	Logger                     *slog.Logger
	Repository                 Repository
	CustomerSupplierRepository CustomerSupplierRepository
	ReportStorage              ReportStorage
	ReportCacheRepository      ReportCacheRepository
	ReportRenderer             CompanyReportRenderer
	ReportNotifier             CompanyReportNotifier
	RNURepository              RNURepository
}

func NewCompanyIndicatorsService(deps ServiceDependencies) (*Service, error) {
	if deps.Repository == nil {
		return nil, errors.New("company indicators repository is required")
	}
	if deps.CustomerSupplierRepository == nil {
		return nil, errors.New("company repository is required")
	}
	if deps.ReportStorage == nil {
		return nil, errors.New("company report storage is required")
	}
	if deps.ReportCacheRepository == nil {
		return nil, errors.New("company report cache repository is required")
	}
	if deps.ReportRenderer == nil {
		return nil, errors.New("company report renderer is required")
	}
	if deps.ReportNotifier == nil {
		return nil, errors.New("company report notifier is required; use NoopCompanyReportNotifier to disable notifications")
	}
	if deps.Logger == nil {
		return nil, errors.New("company indicators logger is required")
	}

	return &Service{
		logger:               deps.Logger,
		repo:                 deps.Repository,
		customerSupplierRepo: deps.CustomerSupplierRepository,
		rnuRepo:              deps.RNURepository,
		reportStorage:        deps.ReportStorage,
		reportCacheRepo:      deps.ReportCacheRepository,
		reportRenderer:       deps.ReportRenderer,
		reportNotifier:       deps.ReportNotifier,
		companyByBINCache:    make(map[string]cachedCompanyInfo),
		now:                  time.Now,
	}, nil
}

func (s *Service) cacheCompanyInfo(item *company.Company) {
	if item == nil || item.BIN == "" {
		return
	}

	now := time.Now()
	s.summaryCacheMu.Lock()
	if s.companyByBINCache == nil {
		s.companyByBINCache = make(map[string]cachedCompanyInfo)
	}
	if len(s.companyByBINCache) >= maxCompanyByBINCacheEntries {
		for bin, entry := range s.companyByBINCache {
			if now.After(entry.expiresAt) {
				delete(s.companyByBINCache, bin)
			}
		}
		if len(s.companyByBINCache) >= maxCompanyByBINCacheEntries {
			clear(s.companyByBINCache)
		}
	}
	s.companyByBINCache[item.BIN] = cachedCompanyInfo{
		company:   item,
		expiresAt: now.Add(summarySupportCacheTTL),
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
