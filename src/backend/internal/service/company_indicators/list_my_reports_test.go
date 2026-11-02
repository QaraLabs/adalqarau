package companyindicators

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	contextinfo "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

type listReportsCache struct {
	rows []companyindicatorsmodel.UserReport
	err  error
}

func (*listReportsCache) GetDailyCompanyReport(context.Context, string, time.Time, string, string) (string, string, time.Time, error) {
	return "", "", time.Time{}, nil
}
func (*listReportsCache) UpsertDailyCompanyReport(context.Context, string, time.Time, string, string, string, string, string) error {
	return nil
}
func (s *listReportsCache) ListUserReports(context.Context, string) ([]companyindicatorsmodel.UserReport, error) {
	return s.rows, s.err
}

type listReportsStorage struct {
	presign func(context.Context, string, string, time.Duration) (string, error)
	calls   int
}

func (*listReportsStorage) UploadFile(context.Context, string, string, []byte, string) (string, error) {
	return "", nil
}
func (s *listReportsStorage) PresignFileDownload(ctx context.Context, bucket, key string, expires time.Duration) (string, error) {
	s.calls++
	return s.presign(ctx, bucket, key, expires)
}
func (*listReportsStorage) FileExists(context.Context, string, string) (bool, error) {
	return false, nil
}
func (*listReportsStorage) GetBucket() string { return "" }

type listReportsCompanies struct {
	getMany func(context.Context, []string) (map[string]*company.Company, error)
	calls   int
}

func (*listReportsCompanies) GetCompanyByBIN(context.Context, string) (*company.Company, error) {
	return nil, nil
}
func (s *listReportsCompanies) GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error) {
	s.calls++
	return s.getMany(ctx, bins)
}

func listReportsContext(t *testing.T) context.Context {
	t.Helper()
	return contextinfo.SetContextInfo(t.Context(), contextinfo.ContextInfo{
		UserID: 1, Username: "report-user", Regions: region.Regions{},
		Roles: auth.UserRoles{auth.UserRoleUser},
	})
}

func TestListMyCompanyReportsAuthAndDependencies(t *testing.T) {
	t.Parallel()

	reports, err := (&Service{logger: slog.New(slog.DiscardHandler)}).ListMyCompanyReports(t.Context())
	require.NoError(t, err)
	assert.Empty(t, reports)

	service := &Service{
		logger: slog.New(slog.DiscardHandler),
		repo:   &stubRepository{}, reportCacheRepo: &listReportsCache{},
		reportStorage:        &listReportsStorage{presign: func(context.Context, string, string, time.Duration) (string, error) { return "", nil }},
		customerSupplierRepo: &listReportsCompanies{getMany: func(context.Context, []string) (map[string]*company.Company, error) { return nil, nil }},
	}
	reports, err = service.ListMyCompanyReports(t.Context())
	require.Error(t, err)
	assert.Nil(t, reports)
	var applicationErr *apperror.Error
	require.ErrorAs(t, err, &applicationErr)
	assert.Equal(t, apperror.CategoryUnauthenticated, applicationErr.Category())
	assert.Equal(t, apperror.ReasonUserNotAuthenticated, applicationErr.Reason())
}

func TestListMyCompanyReportsCapsPresignTTLAtRemainingLifetime(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name       string
		expiresAt  time.Time
		wantExpiry time.Duration
	}{
		{name: "caps long lifetime", expiresAt: now.Add(48 * time.Hour), wantExpiry: CompanyReportDownloadURLTTL},
		{name: "uses exact remaining lifetime", expiresAt: now.Add(90 * time.Minute), wantExpiry: 90 * time.Minute},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var gotExpiry time.Duration
			service := listReportsService(now, []companyindicatorsmodel.UserReport{{BIN: "123", RegionsScope: "no_regions", ExpiresAt: &test.expiresAt}}, func(_ context.Context, _, _ string, expires time.Duration) (string, error) {
				gotExpiry = expires
				return "https://download", nil
			})
			reports, err := service.ListMyCompanyReports(listReportsContext(t))
			require.NoError(t, err)
			require.Len(t, reports, 1)
			assert.Equal(t, test.wantExpiry, gotExpiry)
			assert.Equal(t, "https://download", reports[0].URL)
		})
	}
}

func TestListMyCompanyReportsUnavailableExpiredAndPresignFailureHaveNoURL(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	expired := now.Add(-time.Second)
	valid := now.Add(time.Hour)
	storage := &listReportsStorage{presign: func(context.Context, string, string, time.Duration) (string, error) {
		return "", errors.New("presign unavailable")
	}}
	service := listReportsService(now, []companyindicatorsmodel.UserReport{
		{ID: 1, BIN: "123", RegionsScope: "no_regions", ExpiresAt: nil},
		{ID: 2, BIN: "123", RegionsScope: "no_regions", ExpiresAt: &expired},
		{ID: 3, BIN: "123", RegionsScope: "no_regions", ExpiresAt: &valid},
	}, storage.presign)
	service.reportStorage = storage

	reports, err := service.ListMyCompanyReports(listReportsContext(t))
	require.NoError(t, err)
	require.Len(t, reports, 3)
	assert.Empty(t, reports[0].URL)
	assert.Empty(t, reports[1].URL)
	assert.Empty(t, reports[2].URL)
	assert.Equal(t, 1, storage.calls)
}

func TestListMyCompanyReportsLoadsNamesInBatchAndAllCountsOncePerBIN(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	expires := now.Add(time.Hour)
	summaryCalls := 0
	repo := &stubRepository{getCompanyIndicatorsSummary: func(_ context.Context, bin string, year int32) (*companyindicatorsmodel.IndicatorSummary, error) {
		summaryCalls++
		assert.Equal(t, "123", bin)
		assert.Zero(t, year)
		return fullReportSummary(), nil
	}}
	companies := &listReportsCompanies{getMany: func(_ context.Context, bins []string) (map[string]*company.Company, error) {
		assert.Equal(t, []string{"123"}, bins)
		return map[string]*company.Company{"123": {BIN: "123", NameRu: "Компания"}}, nil
	}}
	service := &Service{
		logger: slog.New(slog.DiscardHandler),
		repo:   repo, reportCacheRepo: &listReportsCache{rows: []companyindicatorsmodel.UserReport{
			{ID: 1, BIN: "123", RegionsScope: "no_regions", ExpiresAt: &expires}, {ID: 2, BIN: "123", RegionsScope: "no_regions", ExpiresAt: &expires},
		}},
		reportStorage:        &listReportsStorage{presign: func(context.Context, string, string, time.Duration) (string, error) { return "url", nil }},
		customerSupplierRepo: companies, now: func() time.Time { return now },
	}

	reports, err := service.ListMyCompanyReports(listReportsContext(t))
	require.NoError(t, err)
	require.Len(t, reports, 2)
	assert.Equal(t, 1, companies.calls)
	assert.Equal(t, 1, summaryCalls)
	assert.Equal(t, "Компания", reports[0].CompanyName)
	assert.Equal(t, companyindicatorsmodel.IndicatorCounts{
		ContractSumIncrease: 1, PartnershipIntensity: 2, AcceleratedPayments: 3,
		SuperDumping: 4, MinimalDumping: 5, JointBidders: 6, AnomalousPrices: 7,
		ContractFragmentation: 8, SeasonalYearEndSpike: 9, DuplicatePlanCosts: 10,
		UnitQuantityAnomalies: 11, DirectAwardConcentration: 12, RepeatedNeed: 13,
		MultiSupplierFragmentation: 14, PaymentWithoutAct: 15,
		SharedSupplierContacts: 16, AnomalousPrepayment: 17,
	}, reports[0].IndicatorCounts)
}

func listReportsService(now time.Time, rows []companyindicatorsmodel.UserReport, presign func(context.Context, string, string, time.Duration) (string, error)) *Service {
	return &Service{
		logger: slog.New(slog.DiscardHandler),
		repo: &stubRepository{getCompanyIndicatorsSummary: func(context.Context, string, int32) (*companyindicatorsmodel.IndicatorSummary, error) {
			return &companyindicatorsmodel.IndicatorSummary{}, nil
		}},
		reportCacheRepo: &listReportsCache{rows: rows}, reportStorage: &listReportsStorage{presign: presign},
		customerSupplierRepo: &listReportsCompanies{getMany: func(context.Context, []string) (map[string]*company.Company, error) {
			return map[string]*company.Company{}, nil
		}},
		now: func() time.Time { return now },
	}
}

func fullReportSummary() *companyindicatorsmodel.IndicatorSummary {
	return &companyindicatorsmodel.IndicatorSummary{
		ContractDiffCount: 1, CustomerSupplierPairCount: 2, ProblematicContractsCount: 3,
		DumpingContractsCount: 4, MinimalDumpingContractsCount: 5, FrequentCobiddersCount: 6,
		AnomalousPricesCount: 7, ContractFragmentationCount: 8, SeasonalYearEndSpikeCount: 9,
		DuplicatePlanCostsCount: 10, UnitQuantityAnomaliesCount: 11,
		IndicatorStats: []companyindicatorsmodel.IndicatorSummaryStat{
			{IndicatorType: companyindicatorsmodel.IndicatorDirectAwardConcentration, TotalCount: 12},
			{IndicatorType: companyindicatorsmodel.IndicatorRepeatedNeed, TotalCount: 13},
			{IndicatorType: companyindicatorsmodel.IndicatorMultiSupplierFragmentation, TotalCount: 14},
			{IndicatorType: companyindicatorsmodel.IndicatorPaymentWithoutAct, TotalCount: 15},
			{IndicatorType: companyindicatorsmodel.IndicatorSharedSupplierContacts, TotalCount: 16},
			{IndicatorType: companyindicatorsmodel.IndicatorAnomalousPrepayment, TotalCount: 17},
		},
	}
}

func TestListMyCompanyReportsReauthorizesSavedScope(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		regions region.Regions
		scope   string
		allowed bool
	}{
		{"downgraded", region.Regions{region.Astana}, "1,2", false},
		{"global to region", region.Regions{region.Astana}, "0", false},
		{"empty assignment report to region", region.Regions{region.Astana}, "no_regions", false},
		{"empty assignments global", nil, "no_regions", true},
		{"global sentinel", region.Regions{region.Unspecified}, "0", true},
		{"global covers regional", nil, "1,2", true},
		{"superset", region.Regions{region.Astana, region.Almaty, region.Shymkent}, "1,2", true},
		{"equal", region.Regions{region.Astana, region.Almaty}, "1,2", true},
		{"disjoint", region.Regions{region.Almaty}, "1", false},
		{"empty legacy scope", nil, "", false},
		{"malformed", nil, "1,broken", false},
		{"unknown region", nil, "999", false},
		{"overflow", nil, "2147483648", false},
		{"negative", nil, "-1", false},
		{"trailing delimiter", nil, "1,", false},
		{"global with malformed region", nil, "0,broken", false},
		{"mixed global scope", region.Regions{region.Astana}, "0,1", false},
		{"global covers mixed scope", nil, "0,1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			expires := now.Add(time.Hour)
			service := listReportsService(now, []companyindicatorsmodel.UserReport{{BIN: "123", RegionsScope: tt.scope, ExpiresAt: &expires}}, func(context.Context, string, string, time.Duration) (string, error) { return "download", nil })
			ctx := contextinfo.SetContextInfo(t.Context(), contextinfo.ContextInfo{Username: "report-user", Regions: tt.regions})
			reports, err := service.ListMyCompanyReports(ctx)
			require.NoError(t, err)
			storage, ok := service.reportStorage.(*listReportsStorage)
			require.True(t, ok)
			companies, ok := service.customerSupplierRepo.(*listReportsCompanies)
			require.True(t, ok)
			if tt.allowed {
				require.Len(t, reports, 1)
				assert.Equal(t, "download", reports[0].URL)
				assert.Equal(t, 1, storage.calls)
			} else {
				assert.Empty(t, reports)
				assert.Zero(t, storage.calls)
				assert.Zero(t, companies.calls)
			}
		})
	}
}

func (*listReportsCache) AddCompanyReportRequester(context.Context, string, string, string) error {
	return nil
}
