package suspiciouscontracts

import (
	"testing"

	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	"github.com/stretchr/testify/require"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func TestParseListFilterV2(t *testing.T) {
	minScore, maxScore := int32(20), int32(80)
	priority := "HIGH"
	filter, err := parseListFilter(&pb.GetSuspiciousContractsRequest{
		CommonFilters: &pbshared.CommonFilters{
			Years: []int32{2025}, Months: []int32{1},
			Search: &pbshared.SearchFilter{CustomerBin: "123"},
		},
		MinRiskScore:  &minScore,
		MaxRiskScore:  &maxScore,
		PriorityLevel: &priority,
	})
	require.NoError(t, err)
	require.Equal(t, []int32{2025}, filter.Years)
	require.Equal(t, "123", filter.CustomerBIN)
	require.Equal(t, 20, *filter.MinScore)
	require.Equal(t, 80, *filter.MaxScore)
	require.Equal(t, "high", filter.RiskLevel)
}

func TestToProtoContractFiltersAdminOnlyFactors(t *testing.T) {
	contract := suspicious_contracts.Contract{
		FactorBreakdown: []suspicious_contracts.FactorBreakdown{
			{Factor: "low_competition", Weight: 0.6, Value: 40, Contribution: 20, Available: true},
			{Factor: "dumping_early_sum_increase", Weight: 0.2, Value: 100, Contribution: 15},
			{Factor: "collusive_competition", Weight: 0.1, Value: 20, Contribution: 10},
		},
		TopReasons: []string{
			"Низкая конкуренция",
			"Сговорная конкуренция",
		},
	}

	admin := toProtoContract(contract, true)
	adminFactorNames := make([]string, 0, len(admin.FactorBreakdowns))
	for _, factor := range admin.FactorBreakdowns {
		adminFactorNames = append(adminFactorNames, factor.Factor)
	}
	require.Equal(t, []string{"low_competition", "dumping_early_sum_increase", "collusive_competition"}, adminFactorNames)
	require.Equal(t, []string{"Низкая конкуренция", "Сговорная конкуренция"}, admin.TopReasons)

	nonAdmin := toProtoContract(contract, false)
	nonAdminFactorNames := make([]string, 0, len(nonAdmin.FactorBreakdowns))
	for _, factor := range nonAdmin.FactorBreakdowns {
		nonAdminFactorNames = append(nonAdminFactorNames, factor.Factor)
	}
	require.Equal(t, []string{"low_competition"}, nonAdminFactorNames)
	require.True(t, nonAdmin.FactorBreakdowns[0].GetAvailable())
	require.Empty(t, nonAdmin.TopReasons)
}
