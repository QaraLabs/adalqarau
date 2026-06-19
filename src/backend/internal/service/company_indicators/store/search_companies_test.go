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

	require.Contains(t, sql, "WHERE ic.bin = sqlc.arg(bin)::text")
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

func readCompanyIndicatorsSQL(t *testing.T) string {
	t.Helper()

	path := filepath.Join("..", "..", "..", "..", "queries", "company_indicators.sql")
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return strings.TrimSpace(string(data))
}
