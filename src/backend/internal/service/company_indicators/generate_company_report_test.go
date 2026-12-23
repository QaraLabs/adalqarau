package companyindicators

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	modelcompanyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

func TestNormalizeRequestedIndicators(t *testing.T) {
	t.Parallel()

	t.Run("empty request returns all indicators", func(t *testing.T) {
		t.Parallel()

		got, err := normalizeRequestedIndicators(nil)
		require.NoError(t, err)
		assert.Equal(t, reportIndicatorsInOrder(), got)
	})

	t.Run("all indicator returns all indicators", func(t *testing.T) {
		t.Parallel()

		got, err := normalizeRequestedIndicators([]modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorContractSumIncrease,
			modelcompanyindicators.IndicatorAll,
		})
		require.NoError(t, err)

		assert.Equal(t, reportIndicatorsInOrder(), got)
	})

	t.Run("keeps only supported values with stable order and dedupe", func(t *testing.T) {
		t.Parallel()

		got, err := normalizeRequestedIndicators([]modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorAnomalousPrices,
			modelcompanyindicators.IndicatorSuperDumping,
			modelcompanyindicators.IndicatorAnomalousPrices,
		})
		require.NoError(t, err)

		assert.Equal(t, []modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorSuperDumping,
			modelcompanyindicators.IndicatorAnomalousPrices,
		}, got)
	})

	t.Run("rejects unsupported values", func(t *testing.T) {
		t.Parallel()

		got, err := normalizeRequestedIndicators([]modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorType("future_indicator"),
		})
		require.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("rejects explicit unspecified", func(t *testing.T) {
		t.Parallel()
		got, err := normalizeRequestedIndicators([]modelcompanyindicators.IndicatorType{modelcompanyindicators.IndicatorUnspecified})
		require.Error(t, err)
		assert.Nil(t, got)
	})
}

func TestGenerateCompanyReportRejectsUnknownDomainIndicator(t *testing.T) {
	t.Parallel()

	service := &Service{logger: slog.New(slog.DiscardHandler), reportStorage: &stubReportStorage{}}
	result, err := service.GenerateCompanyReport(t.Context(), GenerateReportCommand{
		BIN: "123", Year: 2024,
		Indicators: []modelcompanyindicators.IndicatorType{modelcompanyindicators.IndicatorType("future_indicator")},
	})

	require.Error(t, err)
	assert.Nil(t, result)
}

func TestGenerateCompanyReport_CacheHit(t *testing.T) {
	t.Parallel()

	cache := &stubReportCacheRepo{
		getDailyCompanyReport: func(
			_ context.Context,
			_ string,
			_ time.Time,
			_ string,
			_ string,
		) (string, string, time.Time, error) {
			return "reports-bucket", "reports/company/123/cached.docx", time.Now(), nil
		},
	}

	storage := &stubReportStorage{
		bucket: "reports-bucket",
	}
	notifier := &stubCompanyReportNotifier{}

	service := &Service{
		logger:          slog.New(slog.DiscardHandler),
		reportStorage:   storage,
		reportCacheRepo: cache,
		reportNotifier:  notifier,
	}

	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		Regions: region.Regions{3, 1, 3, 2},
	})

	resp, err := service.GenerateCompanyReport(ctx, GenerateReportCommand{
		BIN: "000000000001", Year: 2024,
		Indicators: []modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorSuperDumping,
			modelcompanyindicators.IndicatorAnomalousPrices,
		},
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Contains(
		t,
		resp.URL,
		"https://example.local/reports-bucket/reports/company/123/cached.docx",
	)
	assert.Equal(t, 0, storage.uploadCalls)

	assert.Equal(t, "000000000001", cache.capturedBin)
	assert.Equal(t, "1,2,3", cache.capturedRegionsScope)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorSuperDumping,
			modelcompanyindicators.IndicatorAnomalousPrices,
		}),
		cache.capturedIndicatorsScope,
	)
	assert.Equal(t, 1, notifier.calls)
	assert.Equal(t, "system", notifier.username)
	assert.Equal(t, "000000000001", notifier.bin)
	assert.Contains(
		t,
		notifier.url,
		"https://example.local/reports-bucket/reports/company/123/cached.docx",
	)
}

func TestGenerateCompanyReport_CacheMissGenerateAndSave(t *testing.T) {
	t.Parallel()

	repo := &stubRepository{
		getCompanyIndicators: func(
			_ context.Context,
			_ string,
			_ int32,
			_ *modelcompanyindicators.IndicatorType,
			_, _ uint64,
		) ([]modelcompanyindicators.IndicatorAppearance, error) {
			return []modelcompanyindicators.IndicatorAppearance{}, nil
		},
		getCompanyIndicatorsSummary: func(
			_ context.Context,
			_ string,
			_ int32,
		) (*modelcompanyindicators.IndicatorSummary, error) {
			return &modelcompanyindicators.IndicatorSummary{}, nil
		},
	}

	customers := &stubCustomerSupplierRepository{
		getCompanyByBIN: func(_ context.Context, bin string) (*company.Company, error) {
			return &company.Company{
				BIN:        bin,
				NameRu:     "Test",
				FullNameRu: "Test Company",
			}, nil
		},
		getCompaniesByBINs: func(_ context.Context, _ []string) (map[string]*company.Company, error) {
			return map[string]*company.Company{}, nil
		},
	}

	cache := &stubReportCacheRepo{
		getDailyCompanyReport: func(
			_ context.Context,
			_ string,
			_ time.Time,
			_ string,
			_ string,
		) (string, string, time.Time, error) {
			return "", "", time.Time{}, nil
		},
	}

	storage := &stubReportStorage{
		bucket: "reports-bucket",
	}
	notifier := &stubCompanyReportNotifier{}

	renderer := &stubCompanyReportRenderer{}
	service := &Service{
		logger:               slog.New(slog.DiscardHandler),
		repo:                 repo,
		customerSupplierRepo: customers,
		reportStorage:        storage,
		reportCacheRepo:      cache,
		reportNotifier:       notifier,
		reportRenderer:       renderer,
	}

	ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID:   1,
		Username: "tester",
		Regions:  region.Regions{2, 1, 2},
	})

	resp, err := service.GenerateCompanyReport(ctx, GenerateReportCommand{
		BIN: "000000000001", Year: 2024,
		Indicators: []modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorSuperDumping,
		},
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, int32(2024), renderer.document.Year)
	assert.Empty(t, renderer.document.Appearances)
	assert.Equal(t, 1, storage.uploadCalls)
	assert.Equal(t, 1, cache.upsertCalls)
	assert.Equal(t, "000000000001", cache.capturedBin)
	assert.Equal(t, "1,2", cache.capturedRegionsScope)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorSuperDumping,
		}),
		cache.capturedIndicatorsScope,
	)

	dateKey := currentUTCDate().Format("20060102")
	expectedHash := reportScopeHash(cache.capturedRegionsScope, cache.capturedIndicatorsScope)
	assert.Contains(
		t,
		storage.uploadedKey,
		fmt.Sprintf("reports/company/000000000001/%s/", dateKey),
	)
	assert.Contains(t, storage.uploadedKey, expectedHash)
	assert.Equal(t, 1, notifier.calls)
	assert.Equal(t, "tester", notifier.username)
	assert.Equal(t, "000000000001", notifier.bin)
	assert.Equal(t, resp.URL, notifier.url)

	cache.getDailyCompanyReport = func(context.Context, string, time.Time, string, string) (string, string, time.Time, error) {
		return storage.bucket, storage.uploadedKey, time.Now(), nil
	}
	secondCtx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 2, Username: "second", Regions: region.Regions{1, 2},
	})
	second, err := service.GenerateCompanyReport(secondCtx, GenerateReportCommand{
		BIN: "000000000001", Year: 2024,
		Indicators: []modelcompanyindicators.IndicatorType{modelcompanyindicators.IndicatorSuperDumping},
	})
	require.NoError(t, err)
	require.Equal(t, resp.URL, second.URL)
	assert.Equal(t, 1, storage.uploadCalls)
	assert.Equal(t, 1, cache.upsertCalls)
	assert.Equal(t, []string{"tester", "second"}, cache.requesters)
}

func TestGenerateCompanyReport_PublishedIndicatorsShareCacheAcrossRoles(t *testing.T) {
	t.Parallel()

	repo := &stubRepository{}
	cache := &stubReportCacheRepo{
		getDailyCompanyReport: func(
			_ context.Context,
			_ string,
			_ time.Time,
			_ string,
			indicatorsScope string,
		) (string, string, time.Time, error) {
			return "reports-bucket", indicatorsScope + ".docx", time.Now(), nil
		},
	}
	service := &Service{
		logger:          slog.New(slog.DiscardHandler),
		repo:            repo,
		reportStorage:   &stubReportStorage{bucket: "reports-bucket"},
		reportCacheRepo: cache,
		reportNotifier:  NoopCompanyReportNotifier{},
	}
	request := GenerateReportCommand{
		BIN: "000000000001", Year: 2024,
		Indicators: []modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorSuperDumping,
			modelcompanyindicators.IndicatorSeasonalYearEndSpike,
		},
	}

	adminCtx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 1, Username: "admin", Regions: region.Regions{1},
		Roles: auth.UserRoles{auth.UserRoleAdmin},
	})
	adminEnabled, err := service.GenerateCompanyReport(adminCtx, request)
	require.NoError(t, err)

	adminDisabled, err := service.GenerateCompanyReport(adminCtx, request)
	require.NoError(t, err)

	userCtx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		UserID: 2, Username: "user", Regions: region.Regions{1},
		Roles: auth.UserRoles{auth.UserRoleUser},
	})
	userReport, err := service.GenerateCompanyReport(userCtx, request)
	require.NoError(t, err)

	require.Len(t, cache.capturedScopes, 3)
	assert.Equal(t, []string{"admin", "admin", "user"}, cache.requesters)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorSuperDumping,
			modelcompanyindicators.IndicatorSeasonalYearEndSpike,
		}),
		cache.capturedScopes[0],
	)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorSuperDumping,
			modelcompanyindicators.IndicatorSeasonalYearEndSpike,
		}),
		cache.capturedScopes[1],
	)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]modelcompanyindicators.IndicatorType{
			modelcompanyindicators.IndicatorSuperDumping,
			modelcompanyindicators.IndicatorSeasonalYearEndSpike,
		}),
		cache.capturedScopes[2],
	)
	assert.Equal(t, adminEnabled.URL, adminDisabled.URL)
	assert.Equal(t, adminDisabled.URL, userReport.URL)
}

type stubCompanyReportRenderer struct {
	document CompanyReportDocument
}

func (s *stubCompanyReportRenderer) RenderCompanyReport(document CompanyReportDocument) ([]byte, error) {
	s.document = document
	return []byte("docx"), nil
}

type stubReportStorage struct {
	bucket      string
	uploadCalls int
	uploadedKey string
}

func (s *stubReportStorage) UploadFile(
	_ context.Context,
	_ string,
	key string,
	_ []byte,
	_ string,
) (string, error) {
	s.uploadCalls++
	s.uploadedKey = key

	return key, nil
}

func (s *stubReportStorage) PresignFileDownload(_ context.Context, bucket, key string, _ time.Duration) (string, error) {
	return "https://example.local/" + bucket + "/" + key, nil
}

func (s *stubReportStorage) FileExists(_ context.Context, _, _ string) (bool, error) {
	return true, nil
}

func (s *stubReportStorage) DeleteFile(context.Context, string, string) error { return nil }

func (s *stubReportStorage) GetBucket() string {
	return s.bucket
}

type stubReportCacheRepo struct {
	getDailyCompanyReport func(
		ctx context.Context,
		bin string,
		reportDate time.Time,
		regionsScope string,
		indicatorsScope string,
	) (string, string, time.Time, error)

	capturedBin             string
	capturedRegionsScope    string
	capturedIndicatorsScope string
	capturedScopes          []string

	requesters     []string
	requesterError error
	upsertCalls    int
}

func (s *stubReportCacheRepo) GetDailyCompanyReport(
	ctx context.Context,
	bin string,
	reportDate time.Time,
	regionsScope string,
	indicatorsScope string,
) (string, string, time.Time, error) {
	s.capturedBin = bin
	s.capturedRegionsScope = regionsScope
	s.capturedIndicatorsScope = indicatorsScope
	s.capturedScopes = append(s.capturedScopes, indicatorsScope)

	if s.getDailyCompanyReport != nil {
		return s.getDailyCompanyReport(ctx, bin, reportDate, regionsScope, indicatorsScope)
	}

	return "", "", time.Time{}, nil
}

func (s *stubReportCacheRepo) ListUserReports(
	_ context.Context,
	_ string,
) ([]modelcompanyindicators.UserReport, error) {
	return nil, nil
}

func (s *stubReportCacheRepo) PublishDailyCompanyReport(
	_ context.Context,
	bin string,
	_ time.Time,
	regionsScope string,
	indicatorsScope string,
	_ string,
	_ string,
	_ string,
	_ string,
) (bool, error) {
	s.upsertCalls++
	s.capturedBin = bin
	s.capturedRegionsScope = regionsScope
	s.capturedIndicatorsScope = indicatorsScope

	return true, nil
}

type stubRepository struct {
	getCompanyIndicators func(
		ctx context.Context,
		bin string,
		year int32,
		indicatorType *modelcompanyindicators.IndicatorType,
		limit, offset uint64,
	) ([]modelcompanyindicators.IndicatorAppearance, error)
	getCompanyIndicatorsSummary func(
		ctx context.Context,
		bin string,
		year int32,
	) (*modelcompanyindicators.IndicatorSummary, error)
	getCompanyRiskSummary func(
		ctx context.Context,
		bin string,
		year int32,
	) (*modelcompanyindicators.RiskSummary, error)
	accessibleAdminGatedIndicators func(
		ctx context.Context,
	) (map[modelcompanyindicators.IndicatorType]bool, error)
}

func (s *stubRepository) AccessibleAdminGatedIndicators(
	ctx context.Context,
) (map[modelcompanyindicators.IndicatorType]bool, error) {
	if s.accessibleAdminGatedIndicators != nil {
		return s.accessibleAdminGatedIndicators(ctx)
	}
	return map[modelcompanyindicators.IndicatorType]bool{}, nil
}

func (s *stubRepository) GetCompanyIndicators(
	ctx context.Context,
	bin string,
	year int32,
	indicatorType *modelcompanyindicators.IndicatorType,
	limit, offset uint64,
) ([]modelcompanyindicators.IndicatorAppearance, error) {
	if s.getCompanyIndicators != nil {
		return s.getCompanyIndicators(ctx, bin, year, indicatorType, limit, offset)
	}

	return nil, nil
}

func (s *stubRepository) GetCompanyIndicatorsSummary(
	ctx context.Context,
	bin string,
	year int32,
) (*modelcompanyindicators.IndicatorSummary, error) {
	if s.getCompanyIndicatorsSummary != nil {
		return s.getCompanyIndicatorsSummary(ctx, bin, year)
	}

	return &modelcompanyindicators.IndicatorSummary{}, nil
}

func (s *stubRepository) SearchCompanies(
	_ context.Context,
	_ string,
	_ []modelcompanyindicators.IndicatorType,
	_ modelcompanyindicators.CompanySearchSort,
	_ int32,
	_, _ uint64,
) (*modelcompanyindicators.SearchCompaniesResult, error) {
	return &modelcompanyindicators.SearchCompaniesResult{}, nil
}

func (s *stubRepository) GetCompanyRiskSummary(
	ctx context.Context,
	bin string,
	year int32,
) (*modelcompanyindicators.RiskSummary, error) {
	if s.getCompanyRiskSummary != nil {
		return s.getCompanyRiskSummary(ctx, bin, year)
	}

	return &modelcompanyindicators.RiskSummary{}, nil
}

func (s *stubRepository) GetLastUpdatedAt(_ context.Context) (*time.Time, error) {
	now := time.Now().UTC()
	return &now, nil
}

func (*stubRepository) ListFilterYears(context.Context) ([]int32, error) {
	return nil, nil
}

type stubCustomerSupplierRepository struct {
	getCompanyByBIN    func(ctx context.Context, bin string) (*company.Company, error)
	getCompaniesByBINs func(
		ctx context.Context,
		bins []string,
	) (map[string]*company.Company, error)
}

type stubCompanyReportNotifier struct {
	calls    int
	username string
	bin      string
	url      string
}

func (s *stubCompanyReportNotifier) NotifyCompanyReportGenerated(
	_ context.Context,
	username string,
	bin string,
	url string,
) error {
	s.calls++
	s.username = username
	s.bin = bin
	s.url = url
	return nil
}

func (s *stubCustomerSupplierRepository) GetCompanyByBIN(
	ctx context.Context,
	bin string,
) (*company.Company, error) {
	if s.getCompanyByBIN != nil {
		return s.getCompanyByBIN(ctx, bin)
	}

	return &company.Company{}, nil
}

func (s *stubCustomerSupplierRepository) GetCompaniesByBINs(
	ctx context.Context,
	bins []string,
) (map[string]*company.Company, error) {
	if s.getCompaniesByBINs != nil {
		return s.getCompaniesByBINs(ctx, bins)
	}

	return map[string]*company.Company{}, nil
}

func (s *stubReportCacheRepo) AddCompanyReportRequester(_ context.Context, _, _, requester string) error {
	s.requesters = append(s.requesters, requester)
	return s.requesterError
}

func TestCachedCompanyReportHistoryFailurePreventsLink(t *testing.T) {
	t.Parallel()
	cache := &stubReportCacheRepo{requesterError: errors.New("history unavailable")}
	cache.getDailyCompanyReport = func(context.Context, string, time.Time, string, string) (string, string, time.Time, error) {
		return "bucket", "shared.docx", time.Now(), nil
	}
	service := &Service{logger: slog.New(slog.DiscardHandler), reportCacheRepo: cache, reportStorage: &stubReportStorage{}, reportNotifier: NoopCompanyReportNotifier{}}
	result, err := service.GenerateCompanyReport(authctx.SetContextInfo(t.Context(), authctx.ContextInfo{Username: "second", Regions: region.Regions{1}}), GenerateReportCommand{BIN: "123", Year: 2024})
	require.ErrorContains(t, err, "history unavailable")
	require.Nil(t, result)
}

// reportStore is a storage and the table of daily reports, with the rules of
// PublishDailyCompanyReport.
type reportStore struct {
	*stubReportCacheRepo
	// uploading holds the first uploads back until all of them have started,
	// so that every request has missed the cache.
	uploading sync.WaitGroup

	mu         sync.Mutex
	files      map[string]bool
	published  string
	requesters map[string][]string
	// existsErr fails the check of a stored file.
	existsErr error
}

func (s *reportStore) UploadFile(_ context.Context, _, key string, _ []byte, _ string) (string, error) {
	s.uploading.Done()
	s.uploading.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[key] = true
	return key, nil
}

func (s *reportStore) DeleteFile(_ context.Context, _, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.files, key)
	return nil
}

func (s *reportStore) FileExists(_ context.Context, _, key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.files[key] && s.existsErr == nil, s.existsErr
}

func (*reportStore) PresignFileDownload(_ context.Context, _, key string, _ time.Duration) (string, error) {
	return key, nil
}

func (*reportStore) GetBucket() string { return "reports" }

func (s *reportStore) GetDailyCompanyReport(
	context.Context, string, time.Time, string, string,
) (string, string, time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return "reports", s.published, time.Now(), nil
}

func (s *reportStore) PublishDailyCompanyReport(
	_ context.Context, _ string, _ time.Time, _, _, _, objectKey, _, missingObjectKey string,
) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.published != "" && s.published != missingObjectKey {
		return false, nil
	}
	s.published = objectKey
	return true, nil
}

func (s *reportStore) AddCompanyReportRequester(_ context.Context, _, objectKey, requester string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if objectKey != s.published {
		return errors.New("no such report")
	}
	s.requesters[objectKey] = append(s.requesters[objectKey], requester)
	return nil
}

func newReportStore(uploads int) (*reportStore, *Service) {
	store := &reportStore{
		stubReportCacheRepo: &stubReportCacheRepo{},
		files:               make(map[string]bool),
		requesters:          make(map[string][]string),
	}
	store.uploading.Add(uploads)
	return store, &Service{
		logger: slog.New(slog.DiscardHandler),
		repo: &stubRepository{getCompanyIndicatorsSummary: func(context.Context, string, int32) (*modelcompanyindicators.IndicatorSummary, error) {
			return &modelcompanyindicators.IndicatorSummary{}, nil
		}},
		customerSupplierRepo: &stubCustomerSupplierRepository{getCompanyByBIN: func(_ context.Context, bin string) (*company.Company, error) {
			return &company.Company{BIN: bin}, nil
		}},
		reportStorage: store, reportCacheRepo: store,
		reportNotifier: NoopCompanyReportNotifier{}, reportRenderer: plainReportRenderer{},
	}
}

type plainReportRenderer struct{}

func (plainReportRenderer) RenderCompanyReport(CompanyReportDocument) ([]byte, error) {
	return []byte("docx"), nil
}

func requestReport(ctx context.Context, service *Service, username string) (*GenerateReportResult, error) {
	return service.GenerateCompanyReport(authctx.SetContextInfo(ctx, authctx.ContextInfo{
		Username: username, Regions: region.Regions{1},
	}), GenerateReportCommand{BIN: "000000000001", Year: 2024})
}

// Requests that all miss the cache render the report at the same time. One of
// them publishes it, the others share it, and no other file is left.
func TestSimultaneousRequestsShareOneCompanyReport(t *testing.T) {
	t.Parallel()
	const requests = 4
	store, service := newReportStore(requests)

	urls := make([]string, requests)
	g, ctx := errgroup.WithContext(t.Context())
	for i := range requests {
		g.Go(func() error {
			result, err := requestReport(ctx, service, fmt.Sprintf("user-%d", i))
			if err == nil {
				urls[i] = result.URL
			}
			return err
		})
	}
	require.NoError(t, g.Wait())

	assert.Equal(t, map[string]bool{store.published: true}, store.files)
	for _, url := range urls {
		assert.Equal(t, store.published, url)
	}
	assert.ElementsMatch(t, []string{"user-0", "user-1", "user-2", "user-3"}, store.requesters[store.published])
}

func TestAMissingFileOfACompanyReportIsReplaced(t *testing.T) {
	t.Parallel()
	store, service := newReportStore(1)
	store.published = "lost.docx"

	result, err := requestReport(t.Context(), service, "analyst")
	require.NoError(t, err)

	assert.NotEqual(t, "lost.docx", result.URL)
	assert.Equal(t, store.published, result.URL)
	assert.Equal(t, map[string]bool{store.published: true}, store.files)
}

// A request that loses the race for the report of the day has generated a file
// that is dropped. When the storage cannot confirm the published one just then,
// the report exists all the same, and the request must not end as a failure.
func TestAReportPublishedMeanwhileIsSharedWhenTheStorageCheckFails(t *testing.T) {
	t.Parallel()
	const requests = 2
	store, service := newReportStore(requests)
	store.existsErr = errors.New("storage unavailable")

	urls := make([]string, requests)
	g, ctx := errgroup.WithContext(t.Context())
	for i := range requests {
		g.Go(func() error {
			result, err := requestReport(ctx, service, fmt.Sprintf("user-%d", i))
			if err == nil {
				urls[i] = result.URL
			}
			return err
		})
	}
	require.NoError(t, g.Wait())

	assert.Equal(t, []string{store.published, store.published}, urls)
	assert.Equal(t, map[string]bool{store.published: true}, store.files)
	assert.ElementsMatch(t, []string{"user-0", "user-1"}, store.requesters[store.published])
}

// Without the check nothing tells that the recorded file is gone, so a new one
// could not replace it: the recorded report is shared instead of generating one
// in vain.
func TestARecordedReportIsSharedWhenTheStorageCheckFails(t *testing.T) {
	t.Parallel()
	store, service := newReportStore(0)
	store.published = "recorded.docx"
	store.files["recorded.docx"] = true
	store.existsErr = errors.New("storage unavailable")

	result, err := requestReport(t.Context(), service, "analyst")
	require.NoError(t, err)

	assert.Equal(t, "recorded.docx", result.URL)
	assert.Equal(t, map[string]bool{"recorded.docx": true}, store.files)
	assert.Equal(t, []string{"analyst"}, store.requesters["recorded.docx"])
}
