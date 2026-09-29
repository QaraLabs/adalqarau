package companyindicators

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	companyindicatorsmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchCompaniesUsesIndexedEmptyCountPaths(t *testing.T) {
	t.Parallel()

	pool := &queryPoolStub{}
	repository := NewCompanyIndicatorsRepository(db.New(pool))

	_, err := repository.SearchCompanies(t.Context(), "", nil, companyindicatorsmodel.CompanySearchSortTotalIndicators, 0, 20, 0)
	require.NoError(t, err)
	require.Len(t, pool.queryCalls, 1)
	assert.Contains(t, pool.queryCalls[0].query, "-- name: ListTopCompaniesByCountNoExclusions")

	pool.queryCalls = nil
	_, err = repository.SearchCompanies(
		t.Context(),
		"",
		[]companyindicatorsmodel.IndicatorType{companyindicatorsmodel.IndicatorContractSumIncrease},
		companyindicatorsmodel.CompanySearchSortTotalIndicators, 0,

		20,
		0)

	require.NoError(t, err)
	require.Len(t, pool.queryCalls, 1)
	assert.Contains(
		t,
		pool.queryCalls[0].query,
		"-- name: ListTopCompaniesByCountWithoutContractSumIncrease",
	)

	otherIndicators := []companyindicatorsmodel.IndicatorType{
		companyindicatorsmodel.IndicatorPartnershipIntensity,
		companyindicatorsmodel.IndicatorAcceleratedPayments,
		companyindicatorsmodel.IndicatorSuperDumping,
		companyindicatorsmodel.IndicatorMinimalDumping,
		companyindicatorsmodel.IndicatorJointBidders,
		companyindicatorsmodel.IndicatorAnomalousPrices,
		companyindicatorsmodel.IndicatorContractFragmentation,
		companyindicatorsmodel.IndicatorSeasonalYearEndSpike,
		companyindicatorsmodel.IndicatorDuplicatePlanCosts,
		companyindicatorsmodel.IndicatorUnitQuantityAnomalies,
	}
	for _, indicator := range otherIndicators {
		for _, excluded := range [][]companyindicatorsmodel.IndicatorType{
			{indicator},
			{companyindicatorsmodel.IndicatorContractSumIncrease, indicator},
		} {
			pool.queryCalls = nil
			_, err = repository.SearchCompanies(t.Context(), "", excluded, companyindicatorsmodel.CompanySearchSortTotalIndicators, 0, 20, 0)
			require.NoError(t, err)
			require.Len(t, pool.queryCalls, 1)
			assert.Contains(t, pool.queryCalls[0].query, "-- name: ListTopCompaniesByCount")
			assert.NotContains(
				t,
				pool.queryCalls[0].query,
				"-- name: ListTopCompaniesByCountWithoutContractSumIncrease",
			)
		}
	}

	allIndicators := append(
		[]companyindicatorsmodel.IndicatorType{companyindicatorsmodel.IndicatorContractSumIncrease},
		otherIndicators...,
	)
	pool.queryCalls = nil
	_, err = repository.SearchCompanies(t.Context(), "", allIndicators, companyindicatorsmodel.CompanySearchSortTotalIndicators, 0, 20, 0)
	require.NoError(t, err)
	require.Len(t, pool.queryCalls, 1)
	assert.Contains(t, pool.queryCalls[0].query, "-- name: ListTopCompaniesByCount")
	assert.NotContains(
		t,
		pool.queryCalls[0].query,
		"-- name: ListTopCompaniesByCountWithoutContractSumIncrease",
	)
}

func TestSearchCompaniesSQL_ExactBINUsesEquality(t *testing.T) {
	t.Parallel()

	sql := readCompanyIndicatorsSQL(t)

	require.Contains(t, sql, "WHERE c.bin = sqlc.arg(bin)::text")
	assert.NotContains(t, sql, "WHERE ic.bin = $1")
}

func TestSearchCompaniesSQL_BINPrefixUsesLike(t *testing.T) {
	t.Parallel()

	sql := readCompanyIndicatorsSQL(t)

	require.Contains(t, sql, "WHERE c.bin LIKE sqlc.arg(bin_prefix)::text ESCAPE '\\'")
	assert.NotContains(t, sql, "c.bin LIKE $1")
}

func TestSearchCompaniesSQLAppliesMinimumSignalCountBeforePagination(t *testing.T) {
	t.Parallel()

	sql := readCompanyIndicatorsSQL(t)
	const predicate = "GREATEST(sqlc.arg(minimum_signal_count)::int, 1)"
	assert.Equal(t, 9, strings.Count(sql, predicate))
	assert.NotContains(t, sql, "WHERE total_count > 0")
	assert.NotContains(t, sql, "WHERE ic.total_count > 0")
}

func TestEscapeLikePrefix(t *testing.T) {
	t.Parallel()

	assert.Equal(t, `123\%\_\\%`, escapeLikePrefix(`123%_\`))
}

func TestEscapeLikeContainsTreatsWildcardsLiterally(t *testing.T) {
	t.Parallel()

	assert.Equal(t, `%Береке\%\_\\%`, escapeLikeContains(`Береке%_\`))
	assert.True(t, hasLikeMetacharacters(`Береке%`))
	assert.True(t, hasLikeMetacharacters(`Береке_`))
	assert.True(t, hasLikeMetacharacters(`Береке\`))
	assert.False(t, hasLikeMetacharacters(`Береке`))
}

func TestNumericQueryPreservesUnicodeDigitCompatibility(t *testing.T) {
	t.Parallel()

	assert.True(t, isNumericQuery("123456789012"))
	assert.True(t, isNumericQuery("١٢٣٤٥٦٧٨٩٠١٢"))
	assert.False(t, isNumericQuery("1234_"))
}

func TestCompanySearchSQLKeepsTotalsOnEmptyPagesAndStablePIDOrdering(t *testing.T) {
	t.Parallel()

	sql := readCompanyIndicatorsSQL(t)
	assert.GreaterOrEqual(t, strings.Count(sql, "LEFT JOIN page p ON TRUE"), 5)
	assert.GreaterOrEqual(t, strings.Count(sql, "name_ru, bin, pid"), 3)
	require.Contains(t, sql, "ORDER BY total_count DESC, risk_score DESC, name_ru, bin, pid")
	require.Contains(t, sql, "ORDER BY COALESCE(p.risk_score, 0) DESC, p.total_count DESC, p.name_ru, p.bin, p.pid")
	require.Contains(t, sql, "LEFT JOIN company company_page ON company_page.pid = p.pid")
	assert.NotContains(t, sql, "COUNT(*) OVER()")
	require.Contains(t, sql, "-- name: ListTopCompaniesByCountNoExclusions :many")
	require.Contains(t, sql, "-- name: ListTopCompaniesByCountWithoutContractSumIncrease :many")
	require.Contains(t, sql, "positive_page AS MATERIALIZED")
	require.Contains(t, sql, "zero_page AS MATERIALIZED")
	require.Contains(t, sql, "WHERE cr.risk_score > 0")
	require.Contains(t, sql, "INNER JOIN company c ON c.bin = ic.bin")
}

func TestCompanyNameLiteralFallbackCoversRussianAndKazakhFields(t *testing.T) {
	t.Parallel()

	sql := readCompanyIndicatorsSQL(t)
	for _, field := range []string{"c.name_ru", "c.full_name_ru", "c.name_kk", "c.full_name_kk"} {
		require.Contains(t, sql, "COALESCE("+field+", '') ILIKE sqlc.arg(like_query)::text ESCAPE '\\'")
	}
}

func TestCompanyRiskReadsNightlyProjections(t *testing.T) {
	t.Parallel()

	sql := readCompanyIndicatorsSQL(t)
	start := strings.Index(sql, "-- name: GetProjectedCompanyRiskSummary")
	end := strings.Index(sql, "-- name: SearchCompaniesByExactBin")
	require.NotEqual(t, -1, start)
	require.Greater(t, end, start)

	riskQueries := sql[start:end]
	assert.Contains(t, riskQueries, "FROM analytics_company_risk_yearly")
	assert.Contains(t, riskQueries, "FROM analytics_company_risk_monthly")
	assert.NotContains(t, riskQueries, "suspicious_contract_scores")
	assert.NotContains(t, riskQueries, "suspicious_contract_score_history")
	assert.NotContains(t, riskQueries, "JOIN contracts")
}

func readCompanyIndicatorsSQL(t *testing.T) string {
	t.Helper()

	path := filepath.Join("..", "..", "..", "queries", "company_indicators.sql")
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return strings.TrimSpace(string(data))
}
