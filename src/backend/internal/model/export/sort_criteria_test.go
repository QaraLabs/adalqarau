package export_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSortCriteria_FieldValidation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		criteria export.SortCriteria
		expected export.SortCriteria
	}{
		{
			name: "valid sort criteria with ascending order",
			criteria: export.SortCriteria{
				SortField: "name",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			},
			expected: export.SortCriteria{
				SortField: "name",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			},
		},
		{
			name: "valid sort criteria with descending order",
			criteria: export.SortCriteria{
				SortField: "date",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
			},
			expected: export.SortCriteria{
				SortField: "date",
				SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
			},
		},
		{
			name: "empty sort field",
			criteria: export.SortCriteria{
				SortField: "",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			},
			expected: export.SortCriteria{
				SortField: "",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			},
		},
		{
			name: "unspecified sort order",
			criteria: export.SortCriteria{
				SortField: "id",
				SortOrder: pbshared.SortOrder_SORT_ORDER_UNSPECIFIED,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_ALL,
			},
			expected: export.SortCriteria{
				SortField: "id",
				SortOrder: pbshared.SortOrder_SORT_ORDER_UNSPECIFIED,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_ALL,
			},
		},
		{
			name: "unspecified indicator",
			criteria: export.SortCriteria{
				SortField: "value",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			},
			expected: export.SortCriteria{
				SortField: "value",
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, tc.criteria)
		})
	}
}

func TestSortCriteria_JSONMarshaling(t *testing.T) {
	t.Parallel()

	criteria := export.SortCriteria{
		SortField: "contract_id",
		SortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
		Indicator: pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
	}

	data, err := json.Marshal(criteria)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	var unmarshaled export.SortCriteria
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, criteria, unmarshaled)
}

func TestSortCriteria_ZeroValues(t *testing.T) {
	t.Parallel()

	var criteria export.SortCriteria

	assert.Empty(t, criteria.SortField)
	assert.Equal(t, pbshared.SortOrder(0), criteria.SortOrder)
	assert.Equal(t, pbshared.SortIndicator(0), criteria.Indicator)

	data, err := json.Marshal(criteria)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	var unmarshaled export.SortCriteria
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, criteria, unmarshaled)
}

func TestSortCriteria_EnumValues(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		sortOrder pbshared.SortOrder
		indicator pbshared.SortIndicator
	}{
		{
			name:      "ascending order with contract diff",
			sortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
			indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		},
		{
			name:      "descending order with customer supplier pairs",
			sortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
			indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
		},
		{
			name:      "unspecified order with problematic contracts",
			sortOrder: pbshared.SortOrder_SORT_ORDER_UNSPECIFIED,
			indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		},
		{
			name:      "ascending order with all indicators",
			sortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
			indicator: pbshared.SortIndicator_SORT_INDICATOR_ALL,
		},
		{
			name:      "descending order with dumping contracts",
			sortOrder: pbshared.SortOrder_SORT_ORDER_DESC,
			indicator: pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			criteria := export.SortCriteria{
				SortField: "test_field",
				SortOrder: tc.sortOrder,
				Indicator: tc.indicator,
			}

			assert.Equal(t, tc.sortOrder, criteria.SortOrder)
			assert.Equal(t, tc.indicator, criteria.Indicator)

			data, err := json.Marshal(criteria)
			require.NoError(t, err)
			assert.NotEmpty(t, data)

			var unmarshaled export.SortCriteria
			err = json.Unmarshal(data, &unmarshaled)
			require.NoError(t, err)
			assert.Equal(t, criteria, unmarshaled)
		})
	}
}

func TestSortCriteria_SortFieldValues(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		sortField string
	}{
		{
			name:      "simple field name",
			sortField: "id",
		},
		{
			name:      "snake_case field name",
			sortField: "contract_id",
		},
		{
			name:      "camelCase field name",
			sortField: "contractId",
		},
		{
			name:      "dot notation field name",
			sortField: "contract.id",
		},
		{
			name:      "complex field path",
			sortField: "contract.supplier.company.name",
		},
		{
			name:      "field with numbers",
			sortField: "field123",
		},
		{
			name:      "field with underscores and numbers",
			sortField: "field_123_test",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			criteria := export.SortCriteria{
				SortField: tc.sortField,
				SortOrder: pbshared.SortOrder_SORT_ORDER_ASC,
				Indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			}

			assert.Equal(t, tc.sortField, criteria.SortField)

			data, err := json.Marshal(criteria)
			require.NoError(t, err)
			assert.Contains(t, string(data), tc.sortField)

			var unmarshaled export.SortCriteria
			err = json.Unmarshal(data, &unmarshaled)
			require.NoError(t, err)
			assert.Equal(t, tc.sortField, unmarshaled.SortField)
		})
	}
}
