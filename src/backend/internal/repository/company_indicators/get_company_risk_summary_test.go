package companyindicators

import (
	"testing"

	contextinfo "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetCompanyRiskSummary_MissingNightlyProjectionReturnsZeroRisk(t *testing.T) {
	t.Parallel()

	pool := &queryPoolStub{}
	repository := NewCompanyIndicatorsRepository(db.New(pool))

	summary, err := repository.GetCompanyRiskSummary(contextinfo.SetContextInfo(t.Context(), contextinfo.ContextInfo{}), "123456789012", 2026)
	require.NoError(t, err)
	assert.Zero(t, summary.RiskScore)
	assert.Equal(t, riskLevelLow, summary.RiskLevel)
	assert.Empty(t, summary.Trend)
	require.Len(t, pool.queryRowCalls, 1)
	assert.Contains(t, pool.queryRowCalls[0].query, "-- name: GetProjectedCompanyRiskSummary")
	require.Len(t, pool.queryCalls, 1)
	assert.Contains(t, pool.queryCalls[0].query, "-- name: ListProjectedCompanyRiskTrend")
}
