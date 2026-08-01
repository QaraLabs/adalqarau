package suspiciouscontracts

import (
	"testing"

	"github.com/stretchr/testify/require"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
)

func TestParseListFilterV2(t *testing.T) {
	minScore, maxScore := int32(20), int32(80)
	filter, err := parseListFilter(&pb.GetSuspiciousContractsRequest{
		CommonFilters: &pbshared.CommonFilters{
			Years: []int32{2025}, Months: []int32{1},
			Search: &pbshared.SearchFilter{CustomerBin: "123"},
		},
		MinRiskScore: &minScore,
		MaxRiskScore: &maxScore,
	})
	require.NoError(t, err)
	require.Equal(t, []int32{2025}, filter.Years)
	require.Equal(t, "123", filter.CustomerBIN)
	require.Equal(t, 20, *filter.MinScore)
	require.Equal(t, 80, *filter.MaxScore)
}
