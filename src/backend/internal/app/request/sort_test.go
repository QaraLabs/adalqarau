package request_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
)

func TestSelectDefaultSortCriteria(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		indicator pbshared.SortIndicator
		want      []export.SortCriteria
	}{
		{
			name:      "contract diff indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			want: []export.SortCriteria{
				{
					SortField: "CASE WHEN cd.customer_bin IS NULL OR TRIM(cd.customer_bin) = '' OR cd.supplier_bin IS NULL OR TRIM(cd.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: export.SortOrderAscending,
					Indicator: export.SortIndicatorContractSumIncrease,
				},
				{
					SortField: "cd.last_contract_sum",
					SortOrder: export.SortOrderDescending,
					Indicator: export.SortIndicatorContractSumIncrease,
				},
			},
		},
		{
			name:      "customer supplier pair indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
			want: []export.SortCriteria{
				{
					SortField: "CASE WHEN customer_bin IS NULL OR TRIM(customer_bin) = '' OR supplier_bin IS NULL OR TRIM(supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: export.SortOrderAscending,
					Indicator: export.SortIndicatorPartnershipIntensity,
				},
				{
					SortField: "customer_percentage",
					SortOrder: export.SortOrderDescending,
					Indicator: export.SortIndicatorPartnershipIntensity,
				},
			},
		},
		{
			name:      "problematic contract indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			want: []export.SortCriteria{
				{
					SortField: "CASE WHEN pc.customer_bin IS NULL OR TRIM(pc.customer_bin) = '' OR pc.supplier_bin IS NULL OR TRIM(pc.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: export.SortOrderAscending,
					Indicator: export.SortIndicatorAcceleratedPayments,
				},
				{
					SortField: "pc.pay_date",
					SortOrder: export.SortOrderDescending,
					Indicator: export.SortIndicatorAcceleratedPayments,
				},
			},
		},
		{
			name:      "dumping contract indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			want: []export.SortCriteria{
				{
					SortField: "CASE WHEN dc.customer_bin IS NULL OR TRIM(dc.customer_bin) = '' OR dc.supplier_bin IS NULL OR TRIM(dc.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: export.SortOrderAscending,
					Indicator: export.SortIndicatorSuperDumping,
				},
				{
					SortField: "dc.dumping_percentage",
					SortOrder: export.SortOrderDescending,
					Indicator: export.SortIndicatorSuperDumping,
				},
			},
		},
		{
			name:      "minimal dumping contract indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
			want: []export.SortCriteria{
				{
					SortField: "CASE WHEN mdc.customer_bin IS NULL OR TRIM(mdc.customer_bin) = '' OR mdc.supplier_bin IS NULL OR TRIM(mdc.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: export.SortOrderAscending,
					Indicator: export.SortIndicatorMinimalDumping,
				},
				{
					SortField: "mdc.dumping_percentage",
					SortOrder: export.SortOrderDescending,
					Indicator: export.SortIndicatorMinimalDumping,
				},
			},
		},
		{
			name:      "unspecified indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			want:      []export.SortCriteria{},
		},
		{
			name:      "all indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_ALL,
			want:      []export.SortCriteria{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, request.SelectDefaultSortCriteria(tt.indicator))
		})
	}
}

func TestIndicatorSortQueriesUsesSingleAllowlistedStableIDSort(t *testing.T) {
	t.Parallel()

	got, err := request.IndicatorSortQueries([]export.SortCriteria{
		{SortField: "ignored", SortOrder: export.SortOrderDescending, Indicator: export.SortIndicatorJointBidders},
		{SortField: "ID", SortOrder: export.SortOrderAscending, Indicator: export.SortIndicatorContractSumIncrease},
	}, pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE)

	assert.NoError(t, err)
	assert.Equal(t, []string{"cd.id ASC NULLS LAST"}, got)
}

func TestIndicatorSortQueriesRejectsFieldOutsideAllowList(t *testing.T) {
	t.Parallel()

	got, err := request.IndicatorSortQueries([]export.SortCriteria{
		{SortField: "cd.id; DROP TABLE contracts", Indicator: export.SortIndicatorContractSumIncrease},
	}, pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE)

	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestIndicatorDimensionSortFieldsAreAllowed(t *testing.T) {
	t.Parallel()

	indicators := []pbshared.SortIndicator{
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
	}
	for _, indicator := range indicators {
		assert.True(t, request.IsAllowedClientSortField("YEAR", indicator))
		assert.True(t, request.IsAllowedClientSortField("REGION", indicator))
	}
}
