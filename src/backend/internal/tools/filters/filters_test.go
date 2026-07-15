package filters_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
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
					SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
				},
				{
					SortField: "cd.last_contract_sum",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
				},
			},
		},
		{
			name:      "customer supplier pair indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
			want: []export.SortCriteria{
				{
					SortField: "CASE WHEN customer_bin IS NULL OR TRIM(customer_bin) = '' OR supplier_bin IS NULL OR TRIM(supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
				},
				{
					SortField: "customer_percentage",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
				},
			},
		},
		{
			name:      "problematic contract indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			want: []export.SortCriteria{
				{
					SortField: "CASE WHEN pc.customer_bin IS NULL OR TRIM(pc.customer_bin) = '' OR pc.supplier_bin IS NULL OR TRIM(pc.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
				},
				{
					SortField: "pc.pay_date",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
				},
			},
		},
		{
			name:      "dumping contract indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			want: []export.SortCriteria{
				{
					SortField: "CASE WHEN dc.customer_bin IS NULL OR TRIM(dc.customer_bin) = '' OR dc.supplier_bin IS NULL OR TRIM(dc.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
				},
				{
					SortField: "dc.dumping_percentage",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
				},
			},
		},
		{
			name:      "minimal dumping contract indicator",
			indicator: pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
			want: []export.SortCriteria{
				{
					SortField: "CASE WHEN mdc.customer_bin IS NULL OR TRIM(mdc.customer_bin) = '' OR mdc.supplier_bin IS NULL OR TRIM(mdc.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
				},
				{
					SortField: "mdc.dumping_percentage",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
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

func TestRepackGetIndicatorFilterFiltersMixedCriteriaInOrder(t *testing.T) {
	t.Parallel()

	got, err := filters.RepackGetIndicatorFilter(t.Context(), -1, 2000, []export.SortCriteria{
		{SortField: "ignored", SortOrder: pbshared.SortOrder_SORT_ORDER_DESC, Indicator: pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS},
		{SortField: "contract_sum", SortOrder: pbshared.SortOrder_SORT_ORDER_DESC, Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE},
		{SortField: "customer_name", SortOrder: pbshared.SortOrder_SORT_ORDER_ASC, Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE},
	}, export.SortOption{}, nil, 0, pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE, "", 0)

	assert.NoError(t, err)
	assert.Equal(t, int32(1), got.Page)
	assert.Equal(t, int32(1000), got.Limit)
	assert.Zero(t, got.Offset)
	assert.Equal(t, []string{"contract_sum DESC NULLS LAST", "customer_name ASC NULLS LAST"}, got.SortCriteria)
}

func TestExtractSortCriteria(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		criteria []*pbshared.SortCriteria
		want     []export.SortCriteria
		wantErr  assert.ErrorAssertionFunc
	}{
		{
			name: "valid sort criteria",
			criteria: []*pbshared.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
				},
			},
			want: []export.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
				},
			},
			wantErr: assert.NoError,
		},
		{
			name: "multiple sort criteria",
			criteria: []*pbshared.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
				},
				{
					SortField: "customer_percentage",
					SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
				},
			},
			want: []export.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
				},
				{
					SortField: "customer_percentage",
					SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
				},
			},
			wantErr: assert.NoError,
		},
		{
			name: "empty sort field error",
			criteria: []*pbshared.SortCriteria{
				{
					SortField: "",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
				},
			},
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name:     "empty criteria list",
			criteria: []*pbshared.SortCriteria{},
			want:     nil,
			wantErr:  assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := new(export.SortCriteria).FromProto(tt.criteria)

			tt.wantErr(t, err)
			assert.Equal(t, tt.want, got)
		})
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
					SortField: "contract_sum",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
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
				SortCriteria:    []string{"contract_sum DESC NULLS LAST"},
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
			name:  "ascending sort order",
			page:  1,
			limit: 10,
			sortCriteria: []export.SortCriteria{
				{
					SortField: "contract_date",
					SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
				},
			},
			searchText:      export.SortOption{},
			regions:         region.Regions{region.Astana},
			year:            2023,
			indicator:       pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			faktTradeMethod: "",
			want: export.GetIndicatorFilter{
				Page:            1,
				Limit:           10,
				Offset:          0,
				SortCriteria:    []string{"contract_date ASC NULLS LAST"},
				IsFetchAll:      false,
				SearchText:      export.SortOption{},
				Regions:         region.Regions{region.Astana},
				Year:            2023,
				FaktTradeMethod: "",
			},
			wantErr: assert.NoError,
		},
		{
			name:  "multiple sort criteria",
			page:  1,
			limit: 10,
			sortCriteria: []export.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
				},
				{
					SortField: "contract_date",
					SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
					Indicator: pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
				},
			},
			searchText:      export.SortOption{},
			regions:         region.Regions{region.Astana},
			year:            2023,
			indicator:       pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			faktTradeMethod: "",
			want: export.GetIndicatorFilter{
				Page:   1,
				Limit:  10,
				Offset: 0,
				SortCriteria: []string{
					"contract_sum DESC NULLS LAST",
					"contract_date ASC NULLS LAST",
				},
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
