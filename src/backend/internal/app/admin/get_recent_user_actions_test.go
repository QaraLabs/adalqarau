package admin

import (
	"testing"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	sharedpb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func TestSortIndicatorFromLegacyEvent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		eventID int32
		want    sharedpb.SortIndicator
	}{
		{indicatormodel.LegacyEventContractSumIncrease, sharedpb.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE},
		{indicatormodel.LegacyEventPartnershipIntensity, sharedpb.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY},
		{indicatormodel.LegacyEventAcceleratedPayments, sharedpb.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS},
		{indicatormodel.LegacyEventSuperDumping, sharedpb.SortIndicator_SORT_INDICATOR_SUPER_DUMPING},
		{indicatormodel.LegacyEventMinimalDumping, sharedpb.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING},
		{indicatormodel.LegacyEventJointBidders, sharedpb.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS},
		{indicatormodel.LegacyEventAnomalousPrices, sharedpb.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES},
		{indicatormodel.LegacyEventContractFragmentation, sharedpb.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION},
		{indicatormodel.LegacyEventSeasonalYearEndSpike, sharedpb.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE},
		{indicatormodel.LegacyEventDuplicatePlanCosts, sharedpb.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS},
		{indicatormodel.LegacyEventUnitQuantityAnomalies, sharedpb.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES},
		{999, sharedpb.SortIndicator_SORT_INDICATOR_UNSPECIFIED},
	}
	for _, test := range tests {
		if got := sortIndicatorFromLegacyEvent(test.eventID); got != test.want {
			t.Errorf("event %d mapped to %v, want %v", test.eventID, got, test.want)
		}
	}
}
