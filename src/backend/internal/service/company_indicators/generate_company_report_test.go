package companyindicators

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	modelcompanyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func int32Ptr(v int32) *int32 {
	return &v
}

func TestNormalizeRequestedIndicators(t *testing.T) {
	t.Parallel()

	t.Run("empty request returns all indicators", func(t *testing.T) {
		t.Parallel()

		got := normalizeRequestedIndicators(nil)
		assert.Equal(t, reportIndicatorsInOrder(), got)
	})

	t.Run("all indicator returns all indicators", func(t *testing.T) {
		t.Parallel()

		got := normalizeRequestedIndicators([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			pbshared.SortIndicator_SORT_INDICATOR_ALL,
		})

		assert.Equal(t, reportIndicatorsInOrder(), got)
	})

	t.Run("keeps only supported values with stable order and dedupe", func(t *testing.T) {
		t.Parallel()

		got := normalizeRequestedIndicators([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
		})

		assert.Equal(t, []pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
		}, got)
	})

	t.Run("only unsupported values fallback to all indicators", func(t *testing.T) {
		t.Parallel()

		got := normalizeRequestedIndicators([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
		})

		assert.Equal(t, reportIndicatorsInOrder(), got)
	})
}

func TestBuildSummaryRows(t *testing.T) {
	t.Parallel()

	t.Run("selected indicators are reflected in rows and total", func(t *testing.T) {
		t.Parallel()

		summary := &pb.IndicatorSummary{
			DumpingContractsCount:     11,
			ProblematicContractsCount: 7,
			AnomalousPricesCount:      4,
		}

		rows, total := buildSummaryRows(summary, []pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		})

		assert.Equal(t, []reportSummaryRow{
			{name: "Аномальные цены", count: 4},
			{name: "Супер демпинг", count: 11},
			{name: "Ускоренные оплаты", count: 7},
		}, rows)
		assert.Equal(t, int32(22), total)
	})

	t.Run("nil summary returns zero counts", func(t *testing.T) {
		t.Parallel()

		rows, total := buildSummaryRows(nil, []pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		})

		assert.Equal(t, []reportSummaryRow{
			{name: "Супер демпинг", count: 0},
		}, rows)
		assert.Equal(t, int32(0), total)
	})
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
			return "reports-bucket", "reports/company/123/cached.docx", time.Unix(
				1_770_000_000,
				0,
			), nil
		},
	}

	storage := &stubReportStorage{
		bucket: "reports-bucket",
	}
	notifier := &stubCompanyReportNotifier{}

	service := &Service{
		reportStorage:   storage,
		reportCacheRepo: cache,
		reportNotifier:  notifier,
	}

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		Regions: region.Regions{3, 1, 3, 2},
	})

	resp, err := service.GenerateCompanyReport(ctx, &pb.GenerateCompanyReportRequest{
		Bin: "971240017311",
		Body: &pb.GenerateCompanyReportBody{
			Year: int32Ptr(2024),
			Indicators: []pbshared.SortIndicator{
				pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
				pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			},
		},
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Contains(
		t,
		resp.GetUrl(),
		"https://example.local/reports-bucket/reports/company/123/cached.docx",
	)
	assert.Contains(t, resp.GetUrl(), "?v=")
	assert.Equal(t, 0, storage.uploadCalls)

	assert.Equal(t, "971240017311", cache.capturedBin)
	assert.Equal(t, "1,2,3", cache.capturedRegionsScope)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
		}),
		cache.capturedIndicatorsScope,
	)
	assert.Equal(t, 1, notifier.calls)
	assert.Equal(t, "system", notifier.username)
	assert.Equal(t, "971240017311", notifier.bin)
	assert.Contains(
		t,
		notifier.url,
		"https://example.local/reports-bucket/reports/company/123/cached.docx",
	)
	assert.Contains(t, notifier.url, "?v=")
}

func TestGenerateCompanyReport_CacheMissGenerateAndSave(t *testing.T) {
	t.Parallel()

	repo := &stubRepository{
		getCompanyIndicators: func(
			_ context.Context,
			_ string,
			_ int32,
			_ *pbshared.SortIndicator,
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

	service := &Service{
		repo:                 repo,
		customerSupplierRepo: customers,
		reportStorage:        storage,
		reportCacheRepo:      cache,
		reportNotifier:       notifier,
	}

	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID:   1,
		Username: "tester",
		Regions:  region.Regions{2, 1, 2},
	})

	resp, err := service.GenerateCompanyReport(ctx, &pb.GenerateCompanyReportRequest{
		Bin: "971240017311",
		Body: &pb.GenerateCompanyReportBody{
			Year: int32Ptr(2024),
			Indicators: []pbshared.SortIndicator{
				pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			},
		},
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, 1, storage.uploadCalls)
	assert.Equal(t, 1, cache.upsertCalls)
	assert.Equal(t, "971240017311", cache.capturedBin)
	assert.Equal(t, "1,2", cache.capturedRegionsScope)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		}),
		cache.capturedIndicatorsScope,
	)

	dateKey := currentUTCDate().Format("20060102")
	expectedHash := reportScopeHash(cache.capturedRegionsScope, cache.capturedIndicatorsScope)
	assert.Contains(
		t,
		storage.uploadedKey,
		fmt.Sprintf("reports/company/971240017311/%s/", dateKey),
	)
	assert.Contains(t, storage.uploadedKey, expectedHash)
	assert.Equal(t, 1, notifier.calls)
	assert.Equal(t, "tester", notifier.username)
	assert.Equal(t, "971240017311", notifier.bin)
	assert.Equal(t, resp.GetUrl(), notifier.url)
}

func TestGenerateCompanyReport_PublishedIndicatorsShareCacheAcrossRoles(t *testing.T) {
	t.Parallel()

	enabled := true
	repo := &stubRepository{
		accessibleAdminGatedIndicators: func(
			_ context.Context,
		) (map[pbshared.SortIndicator]bool, error) {
			accessible := map[pbshared.SortIndicator]bool{}
			if enabled {
				accessible[pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE] = true
			}
			return accessible, nil
		},
	}
	cache := &stubReportCacheRepo{
		getDailyCompanyReport: func(
			_ context.Context,
			_ string,
			_ time.Time,
			_ string,
			indicatorsScope string,
		) (string, string, time.Time, error) {
			return "reports-bucket", indicatorsScope + ".docx", time.Unix(1_770_000_000, 0), nil
		},
	}
	service := &Service{
		repo:            repo,
		reportStorage:   &stubReportStorage{bucket: "reports-bucket"},
		reportCacheRepo: cache,
	}
	request := &pb.GenerateCompanyReportRequest{
		Bin: "971240017311",
		Body: &pb.GenerateCompanyReportBody{
			Year: int32Ptr(2024),
			Indicators: []pbshared.SortIndicator{
				pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
				pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
			},
		},
	}

	adminCtx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 1, Username: "admin", Regions: region.Regions{1},
		Roles: auth.UserRoles{auth.UserRoleAdmin},
	})
	adminEnabled, err := service.GenerateCompanyReport(adminCtx, request)
	require.NoError(t, err)

	enabled = false
	adminDisabled, err := service.GenerateCompanyReport(adminCtx, request)
	require.NoError(t, err)

	userCtx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 2, Username: "user", Regions: region.Regions{1},
		Roles: auth.UserRoles{auth.UserRoleUser},
	})
	userReport, err := service.GenerateCompanyReport(userCtx, request)
	require.NoError(t, err)

	require.Len(t, cache.capturedScopes, 3)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		}),
		cache.capturedScopes[0],
	)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		}),
		cache.capturedScopes[1],
	)
	assert.Equal(
		t,
		"2024:public:"+indicatorsScopeKey([]pbshared.SortIndicator{
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		}),
		cache.capturedScopes[2],
	)
	assert.Equal(t, adminEnabled.GetUrl(), adminDisabled.GetUrl())
	assert.Equal(t, adminDisabled.GetUrl(), userReport.GetUrl())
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

func (s *stubReportStorage) GetPermanentFileURL(bucket, key string) (string, error) {
	return "https://example.local/" + bucket + "/" + key, nil
}

func (s *stubReportStorage) FileExists(_ context.Context, _, _ string) (bool, error) {
	return true, nil
}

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

	upsertCalls int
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

func (s *stubReportCacheRepo) UpsertDailyCompanyReport(
	_ context.Context,
	bin string,
	_ time.Time,
	regionsScope string,
	indicatorsScope string,
	_ string,
	_ string,
	_ string,
) error {
	s.upsertCalls++
	s.capturedBin = bin
	s.capturedRegionsScope = regionsScope
	s.capturedIndicatorsScope = indicatorsScope

	return nil
}

func (s *stubReportCacheRepo) TrackE2EObject(context.Context, string, string) error {
	return nil
}

func (s *stubReportCacheRepo) MarkE2EObjectUploaded(context.Context, string, string) error {
	return nil
}

type stubRepository struct {
	getCompanyIndicators func(
		ctx context.Context,
		bin string,
		year int32,
		indicatorType *pbshared.SortIndicator,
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
	) (map[pbshared.SortIndicator]bool, error)
}

func (s *stubRepository) AccessibleAdminGatedIndicators(
	ctx context.Context,
) (map[pbshared.SortIndicator]bool, error) {
	if s.accessibleAdminGatedIndicators != nil {
		return s.accessibleAdminGatedIndicators(ctx)
	}
	return map[pbshared.SortIndicator]bool{}, nil
}

func (s *stubRepository) GetCompanyIndicators(
	ctx context.Context,
	bin string,
	year int32,
	indicatorType *pbshared.SortIndicator,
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
	_ []pbshared.SortIndicator,
	_ int32,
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
