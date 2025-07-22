package tools_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/stretchr/testify/assert"
)

func TestFloatValueOrDash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		f    *float64
		want string
	}{
		{
			name: "non-nil float value",
			f:    func() *float64 { v := 123.456; return &v }(),
			want: "123.46",
		},
		{
			name: "zero value",
			f:    func() *float64 { v := 0.0; return &v }(),
			want: "0.00",
		},
		{
			name: "negative value",
			f:    func() *float64 { v := -99.99; return &v }(),
			want: "-99.99",
		},
		{
			name: "nil float value",
			f:    nil,
			want: "-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tools.FloatValueOrDash(tt.f))
		})
	}
}

func TestStringValueOrDash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		s    *string
		want string
	}{
		{
			name: "non-nil non-empty string",
			s:    func() *string { v := "test value"; return &v }(),
			want: "test value",
		},
		{
			name: "empty string",
			s:    func() *string { v := ""; return &v }(),
			want: "-",
		},
		{
			name: "nil string",
			s:    nil,
			want: "-",
		},
		{
			name: "whitespace string",
			s:    func() *string { v := "   "; return &v }(),
			want: "   ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tools.StringValueOrDash(tt.s))
		})
	}
}

func TestGetTotalPages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		totalCount int
		limit      int32
		want       int
	}{
		{
			name:       "exact division",
			totalCount: 100,
			limit:      10,
			want:       10,
		},
		{
			name:       "with remainder",
			totalCount: 105,
			limit:      10,
			want:       11,
		},
		{
			name:       "single page",
			totalCount: 5,
			limit:      10,
			want:       1,
		},
		{
			name:       "zero total count",
			totalCount: 0,
			limit:      10,
			want:       0,
		},
		{
			name:       "one item per page",
			totalCount: 7,
			limit:      1,
			want:       7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tools.GetTotalPages(tt.totalCount, tt.limit))
		})
	}
}

func TestSelectDefaultSortCriteria(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		indicator pb_shared.SortIndicator
		want      []models.SortCriteria
	}{
		{
			name:      "contract diff indicator",
			indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
			want: []models.SortCriteria{
				{
					SortField: "CASE WHEN cd.customer_bin IS NULL OR TRIM(cd.customer_bin) = '' OR cd.supplier_bin IS NULL OR TRIM(cd.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
				},
				{
					SortField: "c_last.contract_sum",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
				},
			},
		},
		{
			name:      "customer supplier pair indicator",
			indicator: pb_shared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
			want: []models.SortCriteria{
				{
					SortField: "CASE WHEN customer_bin IS NULL OR TRIM(customer_bin) = '' OR supplier_bin IS NULL OR TRIM(supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
				},
				{
					SortField: "customer_percentage",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
				},
			},
		},
		{
			name:      "problematic contract indicator",
			indicator: pb_shared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT,
			want: []models.SortCriteria{
				{
					SortField: "CASE WHEN pc.customer_bin IS NULL OR TRIM(pc.customer_bin) = '' OR pc.supplier_bin IS NULL OR TRIM(pc.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT,
				},
				{
					SortField: "pc.pay_date",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT,
				},
			},
		},
		{
			name:      "dumping contract indicator",
			indicator: pb_shared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT,
			want: []models.SortCriteria{
				{
					SortField: "CASE WHEN dc.customer_bin IS NULL OR TRIM(dc.customer_bin) = '' OR dc.supplier_bin IS NULL OR TRIM(dc.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT,
				},
				{
					SortField: "dc.dumping_percentage",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT,
				},
			},
		},
		{
			name:      "minimal dumping contract indicator",
			indicator: pb_shared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
			want: []models.SortCriteria{
				{
					SortField: "CASE WHEN mdc.customer_bin IS NULL OR TRIM(mdc.customer_bin) = '' OR mdc.supplier_bin IS NULL OR TRIM(mdc.supplier_bin) = '' THEN 1 ELSE 0 END",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
				},
				{
					SortField: "mdc.dumping_percentage",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
				},
			},
		},
		{
			name:      "unspecified indicator",
			indicator: pb_shared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			want:      []models.SortCriteria{},
		},
		{
			name:      "all indicator",
			indicator: pb_shared.SortIndicator_SORT_INDICATOR_ALL,
			want:      []models.SortCriteria{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tools.SelectDefaultSortCriteria(tt.indicator))
		})
	}
}

func TestExtractSortCriteria(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		criteria []*pb_shared.SortCriteria
		want     []models.SortCriteria
		wantErr  assert.ErrorAssertionFunc
	}{
		{
			name: "valid sort criteria",
			criteria: []*pb_shared.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
				},
			},
			want: []models.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
				},
			},
			wantErr: assert.NoError,
		},
		{
			name: "multiple sort criteria",
			criteria: []*pb_shared.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
				},
				{
					SortField: "customer_percentage",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
				},
			},
			want: []models.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
				},
				{
					SortField: "customer_percentage",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
				},
			},
			wantErr: assert.NoError,
		},
		{
			name: "empty sort field error",
			criteria: []*pb_shared.SortCriteria{
				{
					SortField: "",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
					Indicator: pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
				},
			},
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name:     "empty criteria list",
			criteria: []*pb_shared.SortCriteria{},
			want:     nil,
			wantErr:  assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tools.ExtractSortCriteria(tt.criteria)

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
		sortCriteria    []models.SortCriteria
		searchText      models.SortOption
		regions         []int32
		year            int32
		indicator       pb_shared.SortIndicator
		faktTradeMethod string
		want            models.GetIndicatorFilter
		wantErr         assert.ErrorAssertionFunc
	}{
		{
			name:  "valid filter with all parameters",
			page:  2,
			limit: 15,
			sortCriteria: []models.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
				},
			},
			searchText:      models.SortOption{Customer: "test", Supplier: "", ID: ""},
			regions:         []int32{1, 2, 3},
			year:            2023,
			indicator:       pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
			faktTradeMethod: "online",
			want: models.GetIndicatorFilter{
				Page:            2,
				Limit:           15,
				Offset:          15, // (2-1) * 15
				SortCriteria:    []string{"contract_sum DESC NULLS LAST"},
				IsFetchAll:      false,
				SearchText:      models.SortOption{Customer: "test", Supplier: "", ID: ""},
				Regions:         []int32{1, 2, 3},
				Year:            2023,
				FaktTradeMethod: "online",
			},
			wantErr: assert.NoError,
		},
		{
			name:            "page less than 1 defaults to 1",
			page:            0,
			limit:           10,
			sortCriteria:    []models.SortCriteria{},
			searchText:      models.SortOption{},
			regions:         []int32{1},
			year:            2023,
			indicator:       pb_shared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
			faktTradeMethod: "",
			want: models.GetIndicatorFilter{
				Page:   1,
				Limit:  10,
				Offset: 0,
				SortCriteria: []string{
					"CASE WHEN cd.customer_bin IS NULL OR TRIM(cd.customer_bin) = '' OR cd.supplier_bin IS NULL OR TRIM(cd.supplier_bin) = '' THEN 1 ELSE 0 END ASC NULLS LAST",
					"c_last.contract_sum DESC NULLS LAST",
				}, // default sort
				IsFetchAll:      false,
				SearchText:      models.SortOption{},
				Regions:         []int32{1},
				Year:            2023,
				FaktTradeMethod: "",
			},
			wantErr: assert.NoError,
		},
		{
			name:            "limit less than 1 defaults to 20",
			page:            1,
			limit:           0,
			sortCriteria:    []models.SortCriteria{},
			searchText:      models.SortOption{},
			regions:         []int32{1},
			year:            2023,
			indicator:       pb_shared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			faktTradeMethod: "",
			want: models.GetIndicatorFilter{
				Page:            1,
				Limit:           20,
				Offset:          0,
				SortCriteria:    nil, // no default sort for unspecified
				IsFetchAll:      false,
				SearchText:      models.SortOption{},
				Regions:         []int32{1},
				Year:            2023,
				FaktTradeMethod: "",
			},
			wantErr: assert.NoError,
		},
		{
			name:  "ascending sort order",
			page:  1,
			limit: 10,
			sortCriteria: []models.SortCriteria{
				{
					SortField: "contract_date",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
				},
			},
			searchText:      models.SortOption{},
			regions:         []int32{1},
			year:            2023,
			indicator:       pb_shared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			faktTradeMethod: "",
			want: models.GetIndicatorFilter{
				Page:            1,
				Limit:           10,
				Offset:          0,
				SortCriteria:    []string{"contract_date ASC NULLS LAST"},
				IsFetchAll:      false,
				SearchText:      models.SortOption{},
				Regions:         []int32{1},
				Year:            2023,
				FaktTradeMethod: "",
			},
			wantErr: assert.NoError,
		},
		{
			name:  "multiple sort criteria",
			page:  1,
			limit: 10,
			sortCriteria: []models.SortCriteria{
				{
					SortField: "contract_sum",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_DESC,
				},
				{
					SortField: "contract_date",
					SortOrder: pb_shared.SortOrder_SORT_ORDER_ASC,
				},
			},
			searchText:      models.SortOption{},
			regions:         []int32{1},
			year:            2023,
			indicator:       pb_shared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			faktTradeMethod: "",
			want: models.GetIndicatorFilter{
				Page:   1,
				Limit:  10,
				Offset: 0,
				SortCriteria: []string{
					"contract_sum DESC NULLS LAST",
					"contract_date ASC NULLS LAST",
				},
				IsFetchAll:      false,
				SearchText:      models.SortOption{},
				Regions:         []int32{1},
				Year:            2023,
				FaktTradeMethod: "",
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tools.RepackGetIndicatorFilter(
				tt.page,
				tt.limit,
				tt.sortCriteria,
				tt.searchText,
				tt.regions,
				tt.year,
				tt.indicator,
				tt.faktTradeMethod,
			)

			tt.wantErr(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
