package filters_test

import (
	"math"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
	"github.com/stretchr/testify/assert"
)

func TestNormalizePagination(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		page      int32
		limit     int32
		want      filters.Pagination
		wantError error
	}{
		{name: "zero values use defaults", want: filters.Pagination{Page: 1, Limit: 20}},
		{name: "maximum limit is retained", page: 2, limit: 1000, want: filters.Pagination{Page: 2, Limit: 1000, Offset: 1000}},
		{name: "limit above maximum is clamped", page: 2, limit: 1001, want: filters.Pagination{Page: 2, Limit: 1000, Offset: 1000}},
		{name: "largest safe offset", page: math.MaxInt32, limit: 1, want: filters.Pagination{Page: math.MaxInt32, Limit: 1, Offset: math.MaxInt32 - 1}},
		{name: "offset overflow is rejected", page: math.MaxInt32, limit: 2, wantError: filters.ErrPaginationOffsetOverflow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := filters.NormalizePagination(tt.page, tt.limit)
			if tt.wantError != nil {
				assert.ErrorIs(t, err, tt.wantError)
				assert.Equal(t, filters.Pagination{}, got)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

}

func TestCalculateOffsetSupportsExportLimitsAndRejectsOverflow(t *testing.T) {
	t.Parallel()

	offset, err := filters.CalculateOffset(3, 4000)
	assert.NoError(t, err)
	assert.Equal(t, int32(8000), offset)

	_, err = filters.CalculateOffset(600_000, 4000)
	assert.ErrorIs(t, err, filters.ErrPaginationOffsetOverflow)
}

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
			assert.Equal(t, tt.want, filters.SelectDefaultSortCriteria(tt.indicator))
		})
	}
}

func TestRepackGetIndicatorFilterUsesSingleAllowlistedStableIDSort(t *testing.T) {
	t.Parallel()

	got, err := filters.RepackGetIndicatorFilter(t.Context(), -1, 2000, []export.SortCriteria{
		{SortField: "ignored", SortOrder: export.SortOrderDescending, Indicator: export.SortIndicatorJointBidders},
		{SortField: "ID", SortOrder: export.SortOrderAscending, Indicator: export.SortIndicatorContractSumIncrease},
	}, export.SortOption{}, nil, 0, pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE, "", 0)

	assert.NoError(t, err)
	assert.Equal(t, int32(1), got.Page)
	assert.Equal(t, int32(1000), got.Limit)
	assert.Zero(t, got.Offset)
	assert.Equal(t, []string{"cd.id ASC NULLS LAST"}, got.SortCriteria)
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
		assert.True(t, filters.IsAllowedClientSortField("YEAR", indicator))
		assert.True(t, filters.IsAllowedClientSortField("REGION", indicator))
	}
}

func TestRepackGetIndicatorFilter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		page            int32
		limit           int32
		sortCriteria    []export.SortCriteria
		searchText      export.SortOption
		regions         region.Regions
		year            int32
		indicator       pbshared.SortIndicator
		faktTradeMethod string
		status          int32
		want            export.GetIndicatorFilter
		wantErr         assert.ErrorAssertionFunc
	}{
		{
			name:  "valid filter with all parameters",
			page:  2,
			limit: 15,
			sortCriteria: []export.SortCriteria{
				{
					SortField: "ID",
					SortOrder: export.SortOrderDescending,
					Indicator: export.SortIndicatorContractSumIncrease,
				},
			},
			searchText:      export.SortOption{Customer: "test", Supplier: "", ID: ""},
			regions:         region.Regions{region.Astana, region.Almaty, region.Shymkent},
			year:            2023,
			indicator:       pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			faktTradeMethod: "online",
			want: export.GetIndicatorFilter{
				Page:            2,
				Limit:           15,
				Offset:          15, // (2-1) * 15
				SortCriteria:    []string{"cd.id DESC NULLS LAST"},
				IsFetchAll:      false,
				SearchText:      export.SortOption{Customer: "test", Supplier: "", ID: ""},
				Regions:         region.Regions{region.Astana, region.Almaty, region.Shymkent},
				Year:            2023,
				FaktTradeMethod: "online",
			},
			wantErr: assert.NoError,
		},
		{
			name:            "page less than 1 defaults to 1",
			page:            0,
			limit:           10,
			sortCriteria:    []export.SortCriteria{},
			searchText:      export.SortOption{},
			regions:         region.Regions{region.Astana},
			year:            2023,
			indicator:       pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			faktTradeMethod: "",
			want: export.GetIndicatorFilter{
				Page:   1,
				Limit:  10,
				Offset: 0,
				SortCriteria: []string{
					"CASE WHEN cd.customer_bin IS NULL OR TRIM(cd.customer_bin) = '' OR cd.supplier_bin IS NULL OR TRIM(cd.supplier_bin) = '' THEN 1 ELSE 0 END ASC NULLS LAST",
					"cd.last_contract_sum DESC NULLS LAST",
				}, // default sort
				IsFetchAll:      false,
				SearchText:      export.SortOption{},
				Regions:         region.Regions{region.Astana},
				Year:            2023,
				FaktTradeMethod: "",
			},
			wantErr: assert.NoError,
		},
		{
			name:            "limit less than 1 defaults to 20",
			page:            1,
			limit:           0,
			sortCriteria:    []export.SortCriteria{},
			searchText:      export.SortOption{},
			regions:         region.Regions{region.Astana},
			year:            2023,
			indicator:       pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			faktTradeMethod: "",
			want: export.GetIndicatorFilter{
				Page:            1,
				Limit:           20,
				Offset:          0,
				SortCriteria:    nil, // no default sort for unspecified
				IsFetchAll:      false,
				SearchText:      export.SortOption{},
				Regions:         region.Regions{region.Astana},
				Year:            2023,
				FaktTradeMethod: "",
			},
			wantErr: assert.NoError,
		},
		{
			name:  "stable ID ascending sort order",
			page:  1,
			limit: 10,
			sortCriteria: []export.SortCriteria{
				{
					SortField: "ID",
					SortOrder: export.SortOrderAscending,
					Indicator: export.SortIndicatorAcceleratedPayments,
				},
			},
			searchText:      export.SortOption{},
			regions:         region.Regions{region.Astana},
			year:            2023,
			indicator:       pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			faktTradeMethod: "",
			want: export.GetIndicatorFilter{
				Page:            1,
				Limit:           10,
				Offset:          0,
				SortCriteria:    []string{"pc.id ASC NULLS LAST"},
				IsFetchAll:      false,
				SearchText:      export.SortOption{},
				Regions:         region.Regions{region.Astana},
				Year:            2023,
				FaktTradeMethod: "",
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := filters.RepackGetIndicatorFilter(
				t.Context(),
				tt.page,
				tt.limit,
				tt.sortCriteria,
				tt.searchText,
				tt.regions,
				tt.year,
				tt.indicator,
				tt.faktTradeMethod,
				tt.status,
			)

			tt.wantErr(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
