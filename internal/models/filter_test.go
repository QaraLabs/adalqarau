package models_test

import (
	"encoding/json"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetIndicatorFilter_JSONUnmarshal(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"page": 1,
		"limit": 50,
		"offset": 0,
		"sortCriteria": ["name", "date"],
		"isFetchAll": false,
		"searchText": {
			"customer": "Test Customer",
			"supplier": "Test Supplier",
			"id": "12345"
		},
		"regions": [1, 2, 3],
		"year": 2023,
		"faktTradeMethod": "OPEN_TENDER",
		"hidden": true
	}`

	var filter models.GetIndicatorFilter
	err := json.Unmarshal([]byte(jsonData), &filter)
	require.NoError(t, err)

	expected := models.GetIndicatorFilter{
		Page:         1,
		Limit:        50,
		Offset:       0,
		SortCriteria: []string{"name", "date"},
		IsFetchAll:   false,
		SearchText: models.SortOption{
			Customer: "Test Customer",
			Supplier: "Test Supplier",
			ID:       "12345",
		},
		Regions:         []int32{1, 2, 3},
		Year:            2023,
		FaktTradeMethod: "OPEN_TENDER",
		Hidden:          true,
	}

	assert.Equal(t, expected, filter)
}

func TestGetIndicatorFilter_ToJSONB(t *testing.T) {
	t.Parallel()

	filter := models.GetIndicatorFilter{
		Page:         1,
		Limit:        50,
		Offset:       0,
		SortCriteria: []string{"name", "date"},
		IsFetchAll:   false,
		SearchText: models.SortOption{
			Customer: "Test Customer",
			Supplier: "Test Supplier",
			ID:       "12345",
		},
		Regions:         []int32{1, 2, 3},
		Year:            2023,
		FaktTradeMethod: "OPEN_TENDER",
		Hidden:          true,
	}

	jsonData, err := filter.ToJSONB()
	require.NoError(t, err)

	var unmarshaled models.GetIndicatorFilter
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, filter, unmarshaled)
}

func TestSortOption_IsEmpty(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		option   models.SortOption
		expected bool
	}{
		{
			name:     "All fields empty",
			option:   models.SortOption{},
			expected: true,
		},
		{
			name:     "Only Customer set",
			option:   models.SortOption{Customer: "Test"},
			expected: false,
		},
		{
			name:     "Only Supplier set",
			option:   models.SortOption{Supplier: "Test"},
			expected: false,
		},
		{
			name:     "Only ID set",
			option:   models.SortOption{ID: "123"},
			expected: false,
		},
		{
			name: "All fields set",
			option: models.SortOption{
				Customer: "Customer",
				Supplier: "Supplier",
				ID:       "123",
			},
			expected: false,
		},
		{
			name: "Customer and Supplier set, ID empty",
			option: models.SortOption{
				Customer: "Customer",
				Supplier: "Supplier",
			},
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result := tc.option.IsEmpty()
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestGetIndicatorFilter_DefaultValues(t *testing.T) {
	t.Parallel()

	jsonData := `{}`

	var filter models.GetIndicatorFilter
	err := json.Unmarshal([]byte(jsonData), &filter)
	require.NoError(t, err)

	expected := models.GetIndicatorFilter{
		Page:       0,
		IsFetchAll: false,
		SearchText: models.SortOption{},
		Hidden:     false,
	}

	assert.Equal(t, expected, filter)
	assert.True(t, filter.SearchText.IsEmpty())
}

func TestGetIndicatorFilter_JSONMarshal(t *testing.T) {
	t.Parallel()

	filter := models.GetIndicatorFilter{
		Page:         2,
		Limit:        25,
		Offset:       25,
		SortCriteria: []string{"id", "name"},
		IsFetchAll:   true,
		SearchText: models.SortOption{
			Customer: "ABC Corp",
		},
		Regions:         []int32{5, 10},
		Year:            2024,
		FaktTradeMethod: "SINGLE_SOURCE",
		Hidden:          false,
	}

	jsonData, err := json.Marshal(filter)
	require.NoError(t, err)

	var unmarshaled models.GetIndicatorFilter
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, filter, unmarshaled)
}
