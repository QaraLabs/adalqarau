package companyindicators

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	svc "github.com/QaraLabs/adalqarau/src/backend/internal/service/company_indicators"
	contextinfo "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Uses an isolated database and real migrations: projections and query pagination
// must agree, including when one company participates in multiple regions.
func TestCompanyRegionalScopePostgres(t *testing.T) {
	dsn := os.Getenv("ANALYTICS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ANALYTICS_TEST_DATABASE_URL is not set")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	name := fmt.Sprintf("company_regions_%d", time.Now().UnixNano())
	_, err = admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize())
	require.NoError(t, err)
	cfg, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	cfg.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), "DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
		admin.Close()
	})
	migrationDB := stdlib.OpenDB(*cfg.ConnConfig)
	provider, err := goose.NewProvider(goose.DialectPostgres, migrationDB, os.DirFS("../../../migrations"))
	require.NoError(t, err)
	_, err = provider.Up(ctx)
	require.NoError(t, err)
	require.NoError(t, migrationDB.Close())
	_, err = pool.Exec(ctx, `
 INSERT INTO company(pid,bin,name_ru,year) VALUES (1,'111111111111','Fixture company',2026);
 INSERT INTO contracts(id,root_id,fin_year,region_id,customer_bin,supplier_bin) VALUES
 (900001,900001,2026,1,'111111111111','222222222222'),
 (900002,900002,2026,2,'111111111111','333333333333'),
 (900003,900003,2026,1,'111111111111','444444444444'),
 (900007,900007,2026,1,'111111111111','555555555555');
 INSERT INTO indicators.super_dumping(id,customer_bin,supplier_bin,year,region_id,total_contract_sum) VALUES
 (900001,'111111111111','222222222222',2026,1,100),
 (900002,'111111111111','333333333333',2026,2,900),
 (900003,'111111111111','444444444444',2026,1,200);
 INSERT INTO suspicious_contract_scores(contract_id,score,risk_level,algorithm_version) VALUES
 (900001,10,'low',2),(900002,90,'high',2),(900003,30,'low',2),
 (900007,100,'high',1);
 INSERT INTO suspicious_contract_score_history(contract_id,score,risk_level,algorithm_version) VALUES
 (900001,10,'low',2),(900002,90,'high',2),(900003,30,'low',2),
 (900001,100,'high',1);
 `)
	require.NoError(t, err)
	q := db.New(pool)
	tx, err := pool.Begin(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	refreshQueries := q.WithTx(tx)
	for _, refresh := range []func(context.Context) error{refreshQueries.RefreshAnalyticsCompanyIndicatorCounts, refreshQueries.RefreshAnalyticsCompanyIndicatorYearlyCounts, refreshQueries.RefreshAnalyticsCompanyRiskYearly, refreshQueries.RefreshAnalyticsCompanyRiskMonthly, refreshQueries.RefreshRegionalCompanySignals, refreshQueries.RefreshRegionalCompanyRisk, refreshQueries.RefreshRegionalCompanyRiskHistory} {
		require.NoError(t, refresh(ctx))
	}
	require.NoError(t, tx.Commit(ctx))
	_, err = pool.Exec(ctx, "REFRESH MATERIALIZED VIEW mv_company_risk; REFRESH MATERIALIZED VIEW mv_company_risk_trend")
	require.NoError(t, err)
	repository := NewCompanyIndicatorsRepository(q)
	for _, test := range []struct {
		name    string
		regions region.Regions
		missing bool
		ids     []int64
		amount  float64
		risk    int32
	}{
		{name: "global empty", ids: []int64{900001, 900002, 900003}, amount: 1200, risk: 62},
		{name: "region one", regions: region.Regions{1}, ids: []int64{900001, 900003}, amount: 300, risk: 24},
		{name: "region two", regions: region.Regions{2}, ids: []int64{900002}, amount: 900, risk: 90},
		{name: "combined", regions: region.Regions{2, 1, 1}, ids: []int64{900001, 900002, 900003}, amount: 1200, risk: 62},
		{name: "global sentinel", regions: region.Regions{0}, ids: []int64{900001, 900002, 900003}, amount: 1200, risk: 62},
		{name: "missing", missing: true},
		{name: "unassigned concrete", regions: region.Regions{3}},
	} {
		t.Run(test.name, func(t *testing.T) {
			scope := ctx
			if !test.missing {
				scope = contextinfo.SetContextInfo(ctx, contextinfo.ContextInfo{Regions: test.regions})
			}
			var ids []int64
			var amount float64
			for offset := uint64(0); ; offset++ {
				appearances, queryErr := repository.GetCompanyIndicators(scope, "111111111111", 2026, nil, 1, offset)
				require.NoError(t, queryErr)
				if len(appearances) == 0 {
					break
				}
				require.Len(t, appearances, 1)
				ids = append(ids, appearances[0].ID)
				detail, ok := appearances[0].Details.(model.DumpingContractAppearance)
				require.True(t, ok)
				amount += detail.TotalContractSum
				require.Less(t, offset, uint64(5))
			}
			assert.Equal(t, test.ids, ids)
			assert.Equal(t, test.amount, amount)
			summary, queryErr := repository.GetCompanyIndicatorsSummary(scope, "111111111111", 2026)
			require.NoError(t, queryErr)
			assert.Equal(t, int32(len(test.ids)), summary.TotalCount)
			assert.Equal(t, int32(len(test.ids)), summary.DumpingContractsCount)
			risk, queryErr := repository.GetCompanyRiskSummary(scope, "111111111111", 2026)
			require.NoError(t, queryErr)
			assert.Equal(t, test.risk, risk.RiskScore)
			assert.Equal(t, int32(len(test.ids)), risk.SuspiciousContracts)
			if len(test.ids) == 0 {
				assert.Empty(t, risk.RiskLevel)
				assert.Empty(t, risk.Trend)
			} else {
				require.Len(t, risk.Trend, 1)
				assert.Equal(t, test.risk, risk.Trend[0].RiskScore)
				assert.Equal(t, int32(len(test.ids)), risk.Trend[0].ContractsCount)
				assert.Equal(t, risk.SuspiciousContracts, risk.HighRiskContracts+risk.MediumRiskContracts+risk.LowRiskContracts)
			}
			renderer := &regionalReportRenderer{}
			service, serviceErr := svc.NewCompanyIndicatorsService(svc.ServiceDependencies{Repository: repository, CustomerSupplierRepository: regionalCompanyRepository{}, ReportStorage: regionalReportStorage{}, ReportCacheRepository: repository, ReportRenderer: renderer, ReportNotifier: svc.NoopCompanyReportNotifier{}})
			require.NoError(t, serviceErr)
			_, reportErr := service.GenerateCompanyReport(scope, svc.GenerateReportCommand{BIN: "111111111111", Year: 2026, Indicators: []model.IndicatorType{model.IndicatorSuperDumping}})
			if test.missing {
				require.Error(t, reportErr)
			} else {
				require.NoError(t, reportErr)
				require.NotNil(t, renderer.document)
				assert.Equal(t, int32(len(test.ids)), renderer.document.Summary.TotalCount)
				reportIDs := make([]int64, 0, len(renderer.document.Appearances))
				for _, appearance := range renderer.document.Appearances {
					reportIDs = append(reportIDs, appearance.ID)
				}
				assert.ElementsMatch(t, test.ids, reportIDs)
			}
			for _, query := range []string{"111111111111", "111", "Fixture", ""} {
				for _, sort := range []model.CompanySearchSort{model.CompanySearchSortTotalIndicators, model.CompanySearchSortRiskScore} {
					result, searchErr := repository.SearchCompanies(scope, query, nil, sort, 0, 1, 0)
					require.NoError(t, searchErr)
					if len(test.ids) == 0 {
						assert.Empty(t, result.Companies)
						assert.Zero(t, result.TotalCount)
					} else {
						require.Len(t, result.Companies, 1)
						assert.Equal(t, int32(len(test.ids)), result.Companies[0].TotalCount)
						assert.Equal(t, test.risk, result.Companies[0].RiskScore)
						emptyPage, pageErr := repository.SearchCompanies(scope, query, nil, sort, 0, 1, 1)
						require.NoError(t, pageErr)
						assert.Empty(t, emptyPage.Companies)
						assert.Equal(t, result.TotalCount, emptyPage.TotalCount)
					}
				}
			}
		})
	}
	// Insert older and newer rows in different indicator sources: a page must be
	// ordered across sources and retain the authenticated region restriction.
	_, err = pool.Exec(ctx, `
 INSERT INTO indicators.minimal_dumping(id, customer_bin, supplier_bin, year, region_id) VALUES
 (900004, '111111111111', '222222222222', 2027, 1),
 (900005, '111111111111', '222222222222', 2025, 1),
 (900006, '111111111111', '333333333333', 2028, 2);
 `)
	require.NoError(t, err)
	// Appearances and their category counts use the same published snapshot.
	for _, refresh := range []func(context.Context) error{q.RefreshAnalyticsCompanyIndicatorCounts, q.RefreshAnalyticsCompanyIndicatorYearlyCounts, q.RefreshRegionalCompanySignals} {
		require.NoError(t, refresh(ctx))
	}
	repository = NewCompanyIndicatorsRepository(q)
	for _, test := range []struct {
		name    string
		regions region.Regions
		year    int32
		ids     []int64
	}{
		{"all years global", region.Regions{0}, 0, []int64{900006, 900004, 900001, 900002, 900003, 900005}},
		{"all years regional", region.Regions{1}, 0, []int64{900004, 900001, 900003, 900005}},
		{"explicit year", region.Regions{1}, 2026, []int64{900001, 900003}},
	} {
		t.Run(test.name, func(t *testing.T) {
			scope := contextinfo.SetContextInfo(ctx, contextinfo.ContextInfo{Regions: test.regions})
			var ids []int64
			for offset := uint64(0); offset <= uint64(len(test.ids)); offset += 2 {
				rows, queryErr := repository.GetCompanyIndicators(scope, "111111111111", test.year, nil, 2, offset)
				require.NoError(t, queryErr)
				for _, row := range rows {
					ids = append(ids, row.ID)
				}
			}
			assert.Equal(t, test.ids, ids)
			indicator := model.IndicatorMinimalDumping
			rows, queryErr := repository.GetCompanyIndicators(scope, "111111111111", 0, &indicator, 1, 1)
			require.NoError(t, queryErr)
			require.Len(t, rows, 1)
			if test.regions[0] == 0 {
				assert.Equal(t, int64(900004), rows[0].ID)
			} else {
				assert.Equal(t, int64(900005), rows[0].ID)
			}
		})
	}
	t.Run("unscored companies follow scored companies", func(t *testing.T) {
		_, insertErr := pool.Exec(ctx, `
 INSERT INTO company(pid,bin,name_ru,year) VALUES
 (2,'666666666666','V1 only',2026),
 (3,'888888888888','Unknown only',2026);
 INSERT INTO contracts(id,root_id,fin_year,region_id,customer_bin,supplier_bin)
 VALUES (900009,900009,2026,1,'666666666666','777777777777'),
        (900010,900010,2026,1,'888888888888','999999999999');
 INSERT INTO indicators.super_dumping(id,customer_bin,supplier_bin,year,region_id,total_contract_sum)
 VALUES (900009,'666666666666','777777777777',2026,1,100),
        (900010,'888888888888','999999999999',2026,1,100);
 INSERT INTO suspicious_contract_scores(contract_id,score,risk_level,algorithm_version) VALUES
 (900009,100,'high',1), (900010,0,'unknown',2);
 INSERT INTO suspicious_contract_score_history(contract_id,score,risk_level,algorithm_version)
 VALUES (900010,0,'unknown',2);
 `)
		require.NoError(t, insertErr)
		for _, refresh := range []func(context.Context) error{q.RefreshAnalyticsCompanyIndicatorCounts, q.RefreshAnalyticsCompanyIndicatorYearlyCounts, q.RefreshAnalyticsCompanyRiskYearly, q.RefreshAnalyticsCompanyRiskMonthly, q.RefreshRegionalCompanySignals, q.RefreshRegionalCompanyRisk, q.RefreshRegionalCompanyRiskHistory} {
			require.NoError(t, refresh(ctx))
		}
		require.NoError(t, q.RefreshCompanyRiskView(ctx))
		require.NoError(t, q.RefreshCompanyRiskTrendView(ctx))
		for _, regions := range []region.Regions{{0}, {1}} {
			scope := contextinfo.SetContextInfo(ctx, contextinfo.ContextInfo{Regions: regions})
			for _, bin := range []string{"666666666666", "888888888888"} {
				risk, riskErr := repository.GetCompanyRiskSummary(scope, bin, 2026)
				require.NoError(t, riskErr)
				assert.Empty(t, risk.RiskLevel)
				assert.Empty(t, risk.Trend)
				result, searchErr := repository.SearchCompanies(scope, bin, nil, model.CompanySearchSortTotalIndicators, 0, 10, 0)
				require.NoError(t, searchErr)
				require.Len(t, result.Companies, 1)
				assert.Empty(t, result.Companies[0].RiskLevel)
			}
			for offset, wantBIN := range []string{"111111111111", "888888888888", "666666666666"} {
				result, searchErr := repository.SearchCompanies(scope, "", nil, model.CompanySearchSortRiskScore, 0, 1, uint64(offset))
				require.NoError(t, searchErr)
				assert.Equal(t, int32(3), result.TotalCount)
				require.Len(t, result.Companies, 1)
				assert.Equal(t, wantBIN, result.Companies[0].BIN)
			}
		}
	})
	t.Run("BIN appearance indexes", func(t *testing.T) {
		testCompanyAnomalousPricesBINLookup(t, pool, repository)
	})
	t.Run("roadmap BIN candidates", func(t *testing.T) {
		testCompanyRoadmapBINLookup(t, pool)
	})
	t.Run("unit detail lookup indexes", func(t *testing.T) {
		testUnitQuantityLookupPlans(t, pool)
	})
	t.Run("joint and duplicate BIN indexes", func(t *testing.T) {
		testJointAndDuplicateLookupPlans(t, pool)
	})
}

func testCompanyAnomalousPricesBINLookup(t *testing.T, pool *pgxpool.Pool, repository *Repository) {
	t.Helper()
	ctx := t.Context()
	bins := []string{"070340004451", "001240003866", "060140010328", "000340000545", "450740000017", "060340007058", "010840004306", "991040002361", "010940008435", "030641006487", "180240022944", "010840008352", "010940003672", "010540003866", "180840011247", "990240009534", "060340008432", "090540012136", "041040002709"}
	_, err := pool.Exec(ctx, `
 INSERT INTO indicators.anomalous_prices(id, contract_id, contract_plan_id, customer_bin, supplier_bin, year, region_id)
 SELECT n, n, n, lpad(n::text,12,'0'), lpad((n+30000)::text,12,'0'), 2026, 1
 FROM generate_series(1,20000) n;
 `)
	require.NoError(t, err)
	for i, bin := range bins {
		id := int64(100000 + i*3)
		_, err = pool.Exec(ctx, `INSERT INTO indicators.anomalous_prices(id, contract_id, contract_plan_id, customer_bin, supplier_bin, year, region_id, hidden) VALUES
 ($1,$1,$1,$4,$4,2025,1,false),
 ($2,$2,$2,'',$4,2026,2,false),
 ($3,$3,$3,$4,'',2027,1,true)`, id, id+1, id+2, bin)
		require.NoError(t, err)
		global := contextinfo.SetContextInfo(ctx, contextinfo.ContextInfo{Regions: region.Regions{0}})
		rows, queryErr := repository.getAnomalousPricesAppearances(global, bin, 0, 20, 0)
		require.NoError(t, queryErr)
		require.Len(t, rows, 2)
		assert.Equal(t, id+1, rows[0].ID)
		assert.Equal(t, id, rows[1].ID) // Both roles match, but the signal appears once.
		regional := contextinfo.SetContextInfo(ctx, contextinfo.ContextInfo{Regions: region.Regions{1}})
		rows, queryErr = repository.getAnomalousPricesAppearances(regional, bin, 0, 20, 0)
		require.NoError(t, queryErr)
		require.Len(t, rows, 1)
		assert.Equal(t, id, rows[0].ID)
		rows, queryErr = repository.getAnomalousPricesAppearances(global, bin, 2026, 20, 0)
		require.NoError(t, queryErr)
		require.Len(t, rows, 1)
		assert.Equal(t, id+1, rows[0].ID)
	}
	_, err = pool.Exec(ctx, "ANALYZE indicators.anomalous_prices")
	require.NoError(t, err)
	planRows, err := pool.Query(ctx, `EXPLAIN SELECT id,year FROM indicators.anomalous_prices
 WHERE hidden=false AND (customer_bin=$1 OR supplier_bin=$1)
 ORDER BY year DESC,id LIMIT 20`, bins[0])
	require.NoError(t, err)
	plan, err := pgx.CollectRows(planRows, pgx.RowTo[string])
	require.NoError(t, err)
	assert.Contains(t, strings.Join(plan, "\n"), "idx_anomalous_prices_customer_bin")
	assert.Contains(t, strings.Join(plan, "\n"), "idx_anomalous_prices_supplier_bin")
}

type regionalCompanyRepository struct{}

func (regionalCompanyRepository) GetCompanyByBIN(_ context.Context, bin string) (*company.Company, error) {
	return &company.Company{BIN: bin}, nil
}
func (regionalCompanyRepository) GetCompaniesByBINs(context.Context, []string) (map[string]*company.Company, error) {
	return map[string]*company.Company{}, nil
}

type regionalReportStorage struct{}

func (regionalReportStorage) UploadFile(context.Context, string, string, []byte, string) (string, error) {
	return "fixture", nil
}
func (regionalReportStorage) PresignFileDownload(context.Context, string, string, time.Duration) (string, error) {
	return "fixture", nil
}
func (regionalReportStorage) FileExists(context.Context, string, string) (bool, error) {
	return false, nil
}
func (regionalReportStorage) GetBucket() string { return "fixture" }

type regionalReportRenderer struct{ document *svc.CompanyReportDocument }

func (r *regionalReportRenderer) RenderCompanyReport(document svc.CompanyReportDocument) ([]byte, error) {
	r.document = &document
	return []byte("fixture"), nil
}
