package suspiciouscontracts

import (
	"testing"
	"time"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseInclusiveDateRangeUsesAlmatyAndExclusiveNextDay(t *testing.T) {
	t.Parallel()

	fromDate, toDate, err := parseInclusiveDateRange("2026-07-14", "2026-07-15")
	require.NoError(t, err)
	require.NotNil(t, fromDate)
	require.NotNil(t, toDate)
	location, err := time.LoadLocation("Asia/Almaty")
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 7, 14, 0, 0, 0, 0, location), *fromDate)
	assert.Equal(t, time.Date(2026, 7, 16, 0, 0, 0, 0, location), *toDate)
}

func TestParseInclusiveDateRangeRejectsInvertedRange(t *testing.T) {
	t.Parallel()

	_, _, err := parseInclusiveDateRange("2026-07-16", "2026-07-15")
	require.ErrorContains(t, err, "fromDate must not be after toDate")
}

func TestParseListFilterRejectsUnknownValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		req  *pb.GetSuspiciousContractsRequest
	}{
		{name: "risk", req: &pb.GetSuspiciousContractsRequest{RiskLevel: "critical"}},
		{name: "sort field", req: &pb.GetSuspiciousContractsRequest{SortBy: "unknown"}},
		{name: "sort order", req: &pb.GetSuspiciousContractsRequest{SortOrder: "sideways"}},
		{name: "status", req: &pb.GetSuspiciousContractsRequest{StatusIds: []int32{0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseListFilter(tt.req)
			require.Error(t, err)
		})
	}
}

func TestParseListFilterKeepsValidStatusAndDefaults(t *testing.T) {
	t.Parallel()

	filter, err := parseListFilter(&pb.GetSuspiciousContractsRequest{
		RiskLevel: " HIGH ",
		SortBy:    "score",
		SortOrder: "ASC",
		StatusIds: []int32{17, 17},
	})
	require.NoError(t, err)
	assert.Equal(t, "high", filter.RiskLevel)
	assert.Equal(t, "asc", filter.SortOrder)
	assert.Equal(t, []int64{17}, filter.StatusIDs)
	assert.Equal(t, 1, filter.Page)
	assert.Equal(t, defaultSuspiciousPageSize, filter.PageSize)
}
