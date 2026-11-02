package analytics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

func TestScoreHistoryReadsOneContractNewestFirst(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 10, 13, 18, 0, 0, 0, time.UTC)
	fake := &fakeAnalytics{
		columns: []string{"score", "risk_level", "algorithm_version", "calculated_at"},
		rows: []*analyticsv1.Row{{Cells: []*analyticsv1.Cell{
			integerCell(55), textCell("low"), integerCell(2),
			{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(at)}},
		}}},
	}
	reads := newTestClient(t, fake).SuspiciousContractReads()

	from, to := at.AddDate(0, -1, 0), at.AddDate(0, 0, 1)
	points, err := reads.GetScoreHistory(t.Context(), 42, &from, &to, 0, []int64{3})
	require.NoError(t, err)

	require.Len(t, fake.queries, 1)
	request := fake.queries[0]
	assert.Equal(t, "suspicious_contract_score_history", request.GetTable())
	assert.Equal(t, []int32{3}, request.GetScope().GetAllowed().GetRegionIds())
	assert.Equal(t, int64(42), clause(t, request.GetWhere(), "contract_id").GetAnyOf()[0].GetValues()[0].GetInteger())
	bounds := []analyticsv1.Operator{}
	for _, c := range request.GetWhere() {
		if c.GetAnyOf()[0].GetColumn() == "calculated_at" {
			bounds = append(bounds, c.GetAnyOf()[0].GetOp())
		}
	}
	assert.Equal(t, []analyticsv1.Operator{analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, analyticsv1.Operator_OPERATOR_LESS}, bounds,
		"the range is half-open")
	assert.Equal(t, "calculated_at", request.GetOrderBy()[0].GetColumn())
	assert.Equal(t, analyticsv1.SortDirection_SORT_DIRECTION_DESC, request.GetOrderBy()[0].GetDirection())
	assert.Equal(t, uint32(30), request.GetPage().GetLimit(), "an unset limit takes the default")

	require.Len(t, points, 1)
	assert.Equal(t, 55, points[0].Score)
	assert.Equal(t, "low", points[0].RiskLevel)
	assert.Equal(t, 2, points[0].AlgorithmVersion)
	assert.True(t, at.Equal(points[0].CalculatedAt))
}
