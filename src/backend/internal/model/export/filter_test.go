package export_test

import (
	"encoding/json"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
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
		"faktTradeMethod": "OPEN_TENDER"
	}`

	var filter export.GetIndicatorFilter
	err := json.Unmarshal([]byte(jsonData), &filter)
	require.NoError(t, err)

	expected := export.GetIndicatorFilter{
		Page:         1,
		Limit:        50,
		Offset:       0,
		SortCriteria: []string{"name", "date"},
		IsFetchAll:   false,
		SearchText: export.SortOption{
			Customer: "Test Customer",
			Supplier: "Test Supplier",
			ID:       "12345",
		},
		Regions:      region.Regions{region.Astana, region.Almaty, region.Shymkent},
		Years:        []int32{2023},
		TradeMethods: []string{"OPEN_TENDER"},
	}

	assert.Equal(t, expected, filter)
}

func TestGetIndicatorFilter_PersistedYearAndTradeMethodKeys(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		stored           string
		wantYears        []int32
		wantTradeMethods []string
	}{
		{
			name:             "old row holds only the singular keys",
			stored:           `{"year":2023,"faktTradeMethod":"auction"}`,
			wantYears:        []int32{2023},
			wantTradeMethods: []string{"auction"},
		},
		{
			name:             "plural keys win over the first value stored beside them",
			stored:           `{"year":2023,"faktTradeMethod":"auction","years":[2023,2024],"tradeMethods":["auction","tender"]}`,
			wantYears:        []int32{2023, 2024},
			wantTradeMethods: []string{"auction", "tender"},
		},
		{
			name:             "each key falls back on its own",
			stored:           `{"year":2023,"faktTradeMethod":"auction","tradeMethods":["tender"]}`,
			wantYears:        []int32{2023},
			wantTradeMethods: []string{"tender"},
		},
		{name: "unset singular keys add nothing", stored: `{"year":0,"faktTradeMethod":""}`},
		{name: "a non-positive year never filtered", stored: `{"year":-1}`},
		{
			name:             "current row",
			stored:           `{"years":[2024],"tradeMethods":["tender"]}`,
			wantYears:        []int32{2024},
			wantTradeMethods: []string{"tender"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var unload export.Unload
			require.NoError(t, unload.FromRequestJSONB([]byte(tt.stored)))

			assert.Equal(t, tt.wantYears, unload.Request.Years)
			assert.Equal(t, tt.wantTradeMethods, unload.Request.TradeMethods)
		})
	}
}

func TestGetIndicatorFilter_WritesOnlyPluralKeys(t *testing.T) {
	t.Parallel()

	unload := export.Unload{Request: export.GetIndicatorFilter{Years: []int32{2024}, TradeMethods: []string{"tender"}}}

	data, err := unload.ToRequestJSONB()
	require.NoError(t, err)

	var stored map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &stored))
	assert.NotContains(t, stored, "year")
	assert.NotContains(t, stored, "faktTradeMethod")
	assert.JSONEq(t, `[2024]`, string(stored["years"]))
	assert.JSONEq(t, `["tender"]`, string(stored["tradeMethods"]))
}

func TestGetIndicatorFilter_ToJSONB(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		Page:         1,
		Limit:        50,
		Offset:       0,
		SortCriteria: []string{"name", "date"},
		IsFetchAll:   false,
		SearchText: export.SortOption{
			Customer: "Test Customer",
			Supplier: "Test Supplier",
			ID:       "12345",
		},
		Regions:      region.Regions{region.Astana, region.Almaty, region.Shymkent},
		Years:        []int32{2023},
		TradeMethods: []string{"OPEN_TENDER"},
	}

	jsonData, err := filter.ToJSONB()
	require.NoError(t, err)

	var unmarshaled export.GetIndicatorFilter
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, filter, unmarshaled)
}

func TestSortOption_IsEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		option   export.SortOption
		expected bool
	}{
		{
			name:     "All fields empty",
			option:   export.SortOption{},
			expected: true,
		},
		{
			name:     "Only Customer set",
			option:   export.SortOption{Customer: "Test"},
			expected: false,
		},
		{
			name:     "Only Supplier set",
			option:   export.SortOption{Supplier: "Test"},
			expected: false,
		},
		{
			name:     "Only ID set",
			option:   export.SortOption{ID: "123"},
			expected: false,
		},
		{
			name: "All fields set",
			option: export.SortOption{
				Customer: "Customer",
				Supplier: "Supplier",
				ID:       "123",
			},
			expected: false,
		},
		{
			name: "Customer and Supplier set, ID empty",
			option: export.SortOption{
				Customer: "Customer",
				Supplier: "Supplier",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := tt.option.IsEmpty()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetIndicatorFilter_DefaultValues(t *testing.T) {
	t.Parallel()

	jsonData := `{}`

	var filter export.GetIndicatorFilter
	err := json.Unmarshal([]byte(jsonData), &filter)
	require.NoError(t, err)

	expected := export.GetIndicatorFilter{
		Page:       0,
		IsFetchAll: false,
		SearchText: export.SortOption{},
	}

	assert.Equal(t, expected, filter)
	assert.True(t, filter.SearchText.IsEmpty())
}

func TestGetIndicatorFilter_JSONMarshal(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		Page:         2,
		Limit:        25,
		Offset:       25,
		SortCriteria: []string{"id", "name"},
		IsFetchAll:   true,
		SearchText: export.SortOption{
			Customer: "ABC Corp",
		},
		Regions:      region.Regions{region.Akmola, region.Zhambyl},
		Years:        []int32{2024},
		TradeMethods: []string{"SINGLE_SOURCE"},
	}

	jsonData, err := json.Marshal(filter)
	require.NoError(t, err)

	var unmarshaled export.GetIndicatorFilter
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, filter, unmarshaled)
}
