package companyindicators

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
	assert.GreaterOrEqual(t, strings.Count(sql, "name_ru, bin, pid"), 4)
	require.Contains(t, sql, "ORDER BY total_count DESC, risk_score DESC, name_ru, bin, pid")
	require.Contains(t, sql, "ORDER BY risk_score DESC, total_count DESC, name_ru, bin, pid")
	require.Contains(t, sql, "LEFT JOIN company company_page ON company_page.pid = p.pid")
	assert.NotContains(t, sql, "COUNT(*) OVER()")
}

func TestCompanyNameLiteralFallbackCoversRussianAndKazakhFields(t *testing.T) {
	t.Parallel()

	sql := readCompanyIndicatorsSQL(t)
	for _, field := range []string{"c.name_ru", "c.full_name_ru", "c.name_kk", "c.full_name_kk"} {
		require.Contains(t, sql, "COALESCE("+field+", '') ILIKE sqlc.arg(like_query)::text ESCAPE '\\'")
	}
}

func readCompanyIndicatorsSQL(t *testing.T) string {
	t.Helper()

	path := filepath.Join("..", "..", "..", "..", "queries", "company_indicators.sql")
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return strings.TrimSpace(string(data))
}
