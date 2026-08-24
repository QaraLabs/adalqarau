package companyindicators

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompanyRiskProjectionMigrationBackfillsBeforePublication(t *testing.T) {
	t.Parallel()

	path := filepath.Join(
		"..", "..", "..", "migrations",
		"20260824210000_add_company_risk_projections.sql",
	)
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	up, _, found := strings.Cut(string(data), "-- +goose Down")
	require.True(t, found)
	assert.Contains(t, up, "SET LOCAL statement_timeout = '45min'")
	assert.Contains(t, up, "INSERT INTO analytics_company_risk_yearly")
	assert.Contains(t, up, "FROM suspicious_contract_scores AS score")
	assert.Contains(t, up, "INSERT INTO analytics_company_risk_monthly")
	assert.Contains(t, up, "FROM suspicious_contract_score_history AS score")
	assert.Contains(t, up, "ROUND(AVG(score.score) * 0.6 + MAX(score.score) * 0.4)")
	assert.Contains(t, up, "score.score >= 66")
	assert.Contains(t, up, "score.score >= 31 AND score.score < 66")
	assert.Contains(t, up, "COUNT(DISTINCT score.contract_id)")
	assert.Contains(t, up, "SELECT DISTINCT participant.bin")
	assert.Equal(t, 2, strings.Count(up, "ON CONFLICT (bin, year"))
	assert.NotContains(t, up, "TRUNCATE")
	assert.NotContains(t, up, "DELETE FROM suspicious_contract")
	assert.NotContains(t, up, "UPDATE suspicious_contract")
}
