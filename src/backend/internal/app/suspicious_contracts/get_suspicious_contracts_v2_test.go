package suspiciouscontracts

import (
	"testing"
	"time"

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

func TestParseListFilterDateAndStatusFilters(t *testing.T) {
	filter, err := parseListFilter(&pb.GetSuspiciousContractsRequest{
		UpdatedFrom: new("2026-09-01"), UpdatedThrough: new("2026-09-29"),
		ContractStatusIds: []int64{190, 290, 310},
	})
	require.NoError(t, err)
	location, err := time.LoadLocation("Asia/Almaty")
	require.NoError(t, err)
	require.Equal(t, time.Date(2026, 9, 1, 0, 0, 0, 0, location), *filter.FromDate)
	require.Equal(t, time.Date(2026, 9, 30, 0, 0, 0, 0, location), *filter.ToDate)
	require.Equal(t, []int64{190, 290, 310}, filter.StatusIDs)
}

func TestParseListFilterRejectsInvalidDateRange(t *testing.T) {
	for _, request := range []*pb.GetSuspiciousContractsRequest{
		{UpdatedFrom: new("2026-02-30")},
		{UpdatedFrom: new("2026-09-30"), UpdatedThrough: new("2026-09-01")},
	} {
		_, err := parseListFilter(request)
		require.Error(t, err)
	}
}

// The export of the list applies a search by contract, so the list must too.
func TestParseListFilterSearchesByContract(t *testing.T) {
	for name, search := range map[string]*pbshared.SearchFilter{
		"contract identifier":                   {ContractId: " 21345678 "},
		"identifier":                            {Id: "21345678"},
		"contract identifier before identifier": {ContractId: "21345678", Id: "9"},
	} {
		t.Run(name, func(t *testing.T) {
			filter, err := parseListFilter(&pb.GetSuspiciousContractsRequest{
				CommonFilters: &pbshared.CommonFilters{Search: search},
			})
			require.NoError(t, err)
			require.NotNil(t, filter.ContractID)
			require.Equal(t, int64(21345678), *filter.ContractID)
		})
	}

	_, err := parseListFilter(&pb.GetSuspiciousContractsRequest{
		CommonFilters: &pbshared.CommonFilters{Search: &pbshared.SearchFilter{Id: "21-345"}},
	})
	require.Error(t, err, "a search that names no contract must not list every contract")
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
		Reasons: []suspicious_contracts.Reason{
			{Code: "low_competition", Numbers: map[string]float64{"participant_count": 2}},
			{Code: "shared_supplier_contacts", ContactTypes: []string{"phone"}},
		},
	}

	admin := toProtoContract(contract, true)
	adminFactorNames := make([]string, 0, len(admin.FactorBreakdowns))
	for _, factor := range admin.FactorBreakdowns {
		adminFactorNames = append(adminFactorNames, factor.Factor)
	}
	require.Equal(t, []string{"low_competition", "dumping_early_sum_increase", "collusive_competition"}, adminFactorNames)
	require.Equal(t, []string{"Низкая конкуренция", "Сговорная конкуренция"}, admin.TopReasons)
	require.Len(t, admin.Reasons, 2)
	require.InDelta(t, 2, admin.Reasons[0].GetNumbers()["participant_count"], 0)
	require.Equal(t, []string{"phone"}, admin.Reasons[1].GetContactTypes())

	nonAdmin := toProtoContract(contract, false)
	nonAdminFactorNames := make([]string, 0, len(nonAdmin.FactorBreakdowns))
	for _, factor := range nonAdmin.FactorBreakdowns {
		nonAdminFactorNames = append(nonAdminFactorNames, factor.Factor)
	}
	require.Equal(t, []string{"low_competition"}, nonAdminFactorNames)
	require.True(t, nonAdmin.FactorBreakdowns[0].GetAvailable())
	require.Empty(t, nonAdmin.TopReasons)
	require.Empty(t, nonAdmin.Reasons, "a reason can name a factor that only administrators see")
}
