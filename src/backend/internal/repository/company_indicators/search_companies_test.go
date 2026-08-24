package companyindicators

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchCompaniesUsesIndexedEmptyCountPaths(t *testing.T) {
	t.Parallel()

	pool := &queryPoolStub{}
	repository := NewCompanyIndicatorsRepository(db.New(pool))

	_, err := repository.SearchCompanies(t.Context(), "", nil, 1, 0, 20, 0)
	require.NoError(t, err)
	require.Len(t, pool.queryCalls, 1)
	assert.Contains(t, pool.queryCalls[0].query, "-- name: ListTopCompaniesByCountNoExclusions")

	pool.queryCalls = nil
	_, err = repository.SearchCompanies(
		t.Context(),
		"",
		[]pbshared.SortIndicator{pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE},
		1, 0,

		20,
		0)

	require.NoError(t, err)
	require.Len(t, pool.queryCalls, 1)
	assert.Contains(
		t,
		pool.queryCalls[0].query,
		"-- name: ListTopCompaniesByCountWithoutContractSumIncrease",
	)

	otherIndicators := []pbshared.SortIndicator{
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
	}
	for _, indicator := range otherIndicators {
		for _, excluded := range [][]pbshared.SortIndicator{
			{indicator},
			{pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE, indicator},
		} {
			pool.queryCalls = nil
			_, err = repository.SearchCompanies(t.Context(), "", excluded, 1, 0, 20, 0)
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
		[]pbshared.SortIndicator{pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE},
		otherIndicators...,
	)
	pool.queryCalls = nil
	_, err = repository.SearchCompanies(t.Context(), "", allIndicators, 1, 0, 20, 0)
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
	require.Contains(t, sql, "ORDER BY p.risk_score DESC, p.total_count DESC, p.name_ru, p.bin, p.pid")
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
