package jointbidders

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/stretchr/testify/require"
)

func int32Ptr(v int32) *int32 {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}

func stringPtr(v string) *string {
	return &v
}

func TestToPublicJointBiddersEvidenceFiltersAdminOnlyFields(t *testing.T) {
	items := []analysis.FrequentCobidder{
		{
			ParticipantBIN1:                "123",
			ParticipantBIN2:                "456",
			CollusionDistinctWinnerCount:   int32Ptr(2),
			CollusionWinnerSwitchCount:     int32Ptr(1),
			CollusionDistinctCustomerCount: int32Ptr(3),
			CollusionSingleCustomer:        boolPtr(true),
			CollusionMarketENSTRUFamily:    stringPtr("A"),
			CollusionMarketTenderCount:     int32Ptr(10),
			CollusionMarketSupplierCount:   int32Ptr(4),
		},
	}

	admin := toPublicJointBiddersEvidence(items, true)
	require.Len(t, admin, 1)
	require.Equal(t, int32(2), *admin[0].CollusionDistinctWinnerCount)
	require.Equal(t, int32(1), *admin[0].CollusionWinnerSwitchCount)
	require.Equal(t, int32(3), *admin[0].CollusionDistinctCustomerCount)
	require.True(t, *admin[0].CollusionSingleCustomer)
	require.Equal(t, "A", *admin[0].CollusionMarketENSTRUFamily)
	require.Equal(t, int32(10), *admin[0].CollusionMarketTenderCount)
	require.Equal(t, int32(4), *admin[0].CollusionMarketSupplierCount)

	nonAdmin := toPublicJointBiddersEvidence(items, false)
	require.Len(t, nonAdmin, 1)
	require.Nil(t, nonAdmin[0].CollusionDistinctWinnerCount)
	require.Nil(t, nonAdmin[0].CollusionWinnerSwitchCount)
	require.Nil(t, nonAdmin[0].CollusionDistinctCustomerCount)
	require.Nil(t, nonAdmin[0].CollusionSingleCustomer)
	require.Nil(t, nonAdmin[0].CollusionMarketENSTRUFamily)
	require.Nil(t, nonAdmin[0].CollusionMarketTenderCount)
	require.Nil(t, nonAdmin[0].CollusionMarketSupplierCount)
}
