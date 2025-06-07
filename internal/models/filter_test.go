package models_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestGetIndicatorFilter_JSONUnmarshal(t *testing.T) {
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
	if err != nil {
		t.Errorf("Failed to unmarshal GetIndicatorFilter: %v", err)
	}

	if filter.Page != 1 {
		t.Errorf("Expected Page to be 1, got %d", filter.Page)
	}
	if filter.Limit != 50 {
		t.Errorf("Expected Limit to be 50, got %d", filter.Limit)
	}
	if filter.Offset != 0 {
		t.Errorf("Expected Offset to be 0, got %d", filter.Offset)
	}
	if !reflect.DeepEqual(filter.SortCriteria, []string{"name", "date"}) {
		t.Errorf("Expected SortCriteria to be [name, date], got %v", filter.SortCriteria)
	}
	if filter.IsFetchAll != false {
		t.Errorf("Expected IsFetchAll to be false, got %t", filter.IsFetchAll)
	}
	if filter.SearchText.Customer != "Test Customer" {
		t.Errorf(
			"Expected SearchText.Customer to be 'Test Customer', got '%s'",
			filter.SearchText.Customer,
		)
	}
	if filter.SearchText.Supplier != "Test Supplier" {
		t.Errorf(
			"Expected SearchText.Supplier to be 'Test Supplier', got '%s'",
			filter.SearchText.Supplier,
		)
	}
	if filter.SearchText.ID != "12345" {
		t.Errorf("Expected SearchText.ID to be '12345', got '%s'", filter.SearchText.ID)
	}
	if !reflect.DeepEqual(filter.Regions, []int32{1, 2, 3}) {
		t.Errorf("Expected Regions to be [1, 2, 3], got %v", filter.Regions)
	}
	if filter.Year != 2023 {
		t.Errorf("Expected Year to be 2023, got %d", filter.Year)
	}
	if filter.FaktTradeMethod != "OPEN_TENDER" {
		t.Errorf("Expected FaktTradeMethod to be 'OPEN_TENDER', got '%s'", filter.FaktTradeMethod)
	}
	if filter.Hidden != true {
		t.Errorf("Expected Hidden to be true, got %t", filter.Hidden)
	}
}

func TestGetIndicatorFilter_ToJSONB(t *testing.T) {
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
	if err != nil {
		t.Errorf("Failed to convert GetIndicatorFilter to JSONB: %v", err)
	}

	var unmarshaled models.GetIndicatorFilter
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal JSONB data: %v", err)
	}

	if unmarshaled.Page != filter.Page {
		t.Errorf(
			"Page mismatch after ToJSONB/unmarshal: expected %d, got %d",
			filter.Page,
			unmarshaled.Page,
		)
	}
	if unmarshaled.Year != filter.Year {
		t.Errorf(
			"Year mismatch after ToJSONB/unmarshal: expected %d, got %d",
			filter.Year,
			unmarshaled.Year,
		)
	}
	if unmarshaled.SearchText.Customer != filter.SearchText.Customer {
		t.Errorf(
			"SearchText.Customer mismatch after ToJSONB/unmarshal: expected %s, got %s",
			filter.SearchText.Customer,
			unmarshaled.SearchText.Customer,
		)
	}
}

func TestSortOption_IsEmpty(t *testing.T) {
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
			result := tc.option.IsEmpty()
			if result != tc.expected {
				t.Errorf(
					"Expected IsEmpty() to return %t, got %t for %+v",
					tc.expected,
					result,
					tc.option,
				)
			}
		})
	}
}

func TestGetIndicatorFilter_DefaultValues(t *testing.T) {
	jsonData := `{}`

	var filter models.GetIndicatorFilter
	err := json.Unmarshal([]byte(jsonData), &filter)
	if err != nil {
		t.Errorf("Failed to unmarshal empty GetIndicatorFilter: %v", err)
	}

	if filter.Page != 0 {
		t.Errorf("Expected Page to be 0 (default), got %d", filter.Page)
	}
	if filter.IsFetchAll != false {
		t.Errorf("Expected IsFetchAll to be false (default), got %t", filter.IsFetchAll)
	}
	if !filter.SearchText.IsEmpty() {
		t.Errorf("Expected SearchText to be empty, got %+v", filter.SearchText)
	}
	if filter.Hidden != false {
		t.Errorf("Expected Hidden to be false (default), got %t", filter.Hidden)
	}
}

func TestGetIndicatorFilter_JSONMarshal(t *testing.T) {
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
	if err != nil {
		t.Errorf("Failed to marshal GetIndicatorFilter: %v", err)
	}

	var unmarshaled models.GetIndicatorFilter
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal marshaled GetIndicatorFilter: %v", err)
	}

	if !reflect.DeepEqual(filter, unmarshaled) {
		t.Errorf(
			"Filter mismatch after marshal/unmarshal: expected %+v, got %+v",
			filter,
			unmarshaled,
		)
	}
}
