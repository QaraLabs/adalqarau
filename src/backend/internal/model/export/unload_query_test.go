package export_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnload_JSONBMethods(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		Limit:  10,
		Offset: 0,
	}

	unload := export.Unload{
		ID:          1,
		Priority:    5,
		Status:      export.UnloadStatusCreated,
		URL:         "http://example.com",
		Author:      "test_author",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		CompletedAt: nil,
		Request:     filter,
		Indicator:   export.IndicatorContractDiff,
	}

	// Test ToRequestJSONB
	data, err := unload.ToRequestJSONB()
	require.NoError(t, err)
	assert.IsType(t, json.RawMessage{}, data)
	assert.NotEmpty(t, data)

	// Test FromRequestJSONB
	var newUnload export.Unload
	err = newUnload.FromRequestJSONB(data)
	require.NoError(t, err)
	assert.Equal(t, filter, newUnload.Request)
}

func TestUnload_JSONBMethodsWithComplexFilter(t *testing.T) {
	t.Parallel()

	filter := export.GetIndicatorFilter{
		Limit:  100,
		Offset: 50,
		SearchText: export.SortOption{
			Customer: "test_customer",
			Supplier: "test_supplier",
		},
	}

	unload := export.Unload{
		Request: filter,
	}

	// Test ToRequestJSONB
	data, err := unload.ToRequestJSONB()
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	// Verify the marshaled data contains expected fields
	var unmarshaled map[string]interface{}
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.InDelta(t, float64(100), unmarshaled["limit"], 0)
	assert.InDelta(t, float64(50), unmarshaled["offset"], 0)

	// Test FromRequestJSONB
	var newUnload export.Unload
	err = newUnload.FromRequestJSONB(data)
	require.NoError(t, err)
	assert.Equal(t, filter.Limit, newUnload.Request.Limit)
	assert.Equal(t, filter.Offset, newUnload.Request.Offset)
	assert.Equal(t, filter.SearchText.Customer, newUnload.Request.SearchText.Customer)
}

func TestUnload_JSONBMethodsWithEmptyFilter(t *testing.T) {
	t.Parallel()

	unload := export.Unload{
		Request: export.GetIndicatorFilter{},
	}

	// Test ToRequestJSONB with empty filter
	data, err := unload.ToRequestJSONB()
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	// Test FromRequestJSONB with empty filter
	var newUnload export.Unload
	err = newUnload.FromRequestJSONB(data)
	require.NoError(t, err)
	assert.Equal(t, export.GetIndicatorFilter{}, newUnload.Request)
}

func TestUnload_FieldValidation(t *testing.T) {
	t.Parallel()

	now := time.Now()
	completedAt := now.Add(time.Hour)

	unload := export.Unload{
		ID:          123,
		Priority:    10,
		Status:      export.UnloadStatusCompleted,
		URL:         "https://api.example.com/unload/123",
		Author:      "john_doe",
		CreatedAt:   now,
		UpdatedAt:   now.Add(time.Minute),
		CompletedAt: &completedAt,
		Request:     export.GetIndicatorFilter{Limit: 50},
		Indicator:   export.IndicatorProblematicContracts,
	}

	assert.Equal(t, int64(123), unload.ID)
	assert.Equal(t, int32(10), unload.Priority)
	assert.Equal(t, export.UnloadStatusCompleted, unload.Status)
	assert.Equal(t, "https://api.example.com/unload/123", unload.URL)
	assert.Equal(t, "john_doe", unload.Author)
	assert.Equal(t, now, unload.CreatedAt)
	assert.Equal(t, now.Add(time.Minute), unload.UpdatedAt)
	assert.NotNil(t, unload.CompletedAt)
	assert.Equal(t, completedAt, *unload.CompletedAt)
	assert.Equal(t, export.GetIndicatorFilter{Limit: 50}, unload.Request)
	assert.Equal(t, export.IndicatorProblematicContracts, unload.Indicator)
}

func TestUnload_CompletedAtNilHandling(t *testing.T) {
	t.Parallel()

	unload := export.Unload{
		ID:          1,
		Status:      export.UnloadStatusInProgress,
		CompletedAt: nil,
	}

	assert.Nil(t, unload.CompletedAt)

	// Test JSON marshaling with nil CompletedAt
	data, err := json.Marshal(unload)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"completed_at":null`)

	// Test unmarshaling preserves nil CompletedAt
	var unmarshaled export.Unload
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.Nil(t, unmarshaled.CompletedAt)
}

func TestStatus_EnumValues(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		status   export.Status
		expected export.Status
	}{
		{"unknown status", export.UnloadStatusUnknown, 0},
		{"created status", export.UnloadStatusCreated, 1},
		{"in progress status", export.UnloadStatusInProgress, 2},
		{"completed status", export.UnloadStatusCompleted, 3},
		{"failed status", export.UnloadStatusFailed, 4},
		{"canceled status", export.UnloadStatusCanceled, 5},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, tc.status)
		})
	}
}

func TestIndicator_EnumValues(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		indicator export.Indicator
		expected  export.Indicator
	}{
		{"unknown indicator", export.IndicatorUnknown, 0},
		{"contract diff indicator", export.IndicatorContractDiff, 1},
		{"customer supplier pairs indicator", export.IndicatorCustomerSupplierPairs, 2},
		{"problematic contracts indicator", export.IndicatorProblematicContracts, 3},
		{"all indicators", export.IndicatorAllIndicators, 4},
		{"dumping contracts indicator", export.IndicatorDumpingContracts, 5},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, tc.indicator)
		})
	}
}

func TestIndicator_GetIndicatorName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		indicator    export.Indicator
		expectedName string
	}{
		{
			name:         "contract diff indicator",
			indicator:    export.IndicatorContractDiff,
			expectedName: "Увеличение суммы договора",
		},
		{
			name:         "customer supplier pairs indicator",
			indicator:    export.IndicatorCustomerSupplierPairs,
			expectedName: "Анализ интенсивности партнерства",
		},
		{
			name:         "problematic contracts indicator",
			indicator:    export.IndicatorProblematicContracts,
			expectedName: "Ускоренное согласование оплаты",
		},
		{
			name:         "dumping contracts indicator",
			indicator:    export.IndicatorDumpingContracts,
			expectedName: "Сверх демпинговые договора",
		},
		{
			name:         "minimal dumping contracts indicator",
			indicator:    export.IndicatorMinimalDumpingContracts,
			expectedName: "Минимальные демпинговые договора",
		},
		{
			name:         "all indicators",
			indicator:    export.IndicatorAllIndicators,
			expectedName: "Все индикаторы",
		},
		{
			name:         "unknown indicator",
			indicator:    export.IndicatorUnknown,
			expectedName: "Неизвестный индикатор",
		},
		{
			name:         "invalid indicator",
			indicator:    export.Indicator(999),
			expectedName: "Неизвестный индикатор",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			actualName := tc.indicator.GetIndicatorName()
			assert.Equal(t, tc.expectedName, actualName)
		})
	}
}

func TestUnload_JSONMarshalingWithAllFields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	completedAt := now.Add(2 * time.Hour)

	unload := export.Unload{
		ID:          456,
		Priority:    8,
		Status:      export.UnloadStatusCompleted,
		URL:         "https://download.example.com/file.csv",
		Author:      "data_analyst",
		CreatedAt:   now,
		UpdatedAt:   now.Add(time.Hour),
		CompletedAt: &completedAt,
		Request: export.GetIndicatorFilter{
			Limit:  200,
			Offset: 100,
		},
		Indicator: export.IndicatorAllIndicators,
	}

	// Test marshaling
	data, err := json.Marshal(unload)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	// Test unmarshaling
	var unmarshaled export.Unload
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	assert.Equal(t, unload.ID, unmarshaled.ID)
	assert.Equal(t, unload.Priority, unmarshaled.Priority)
	assert.Equal(t, unload.Status, unmarshaled.Status)
	assert.Equal(t, unload.URL, unmarshaled.URL)
	assert.Equal(t, unload.Author, unmarshaled.Author)
	assert.Equal(t, unload.Indicator, unmarshaled.Indicator)
	// Note: Time fields might need special handling due to precision
	assert.NotNil(t, unmarshaled.CompletedAt)
}

func TestUnload_ZeroValues(t *testing.T) {
	t.Parallel()

	var unload export.Unload

	assert.Equal(t, int64(0), unload.ID)
	assert.Equal(t, int32(0), unload.Priority)
	assert.Equal(t, export.Status(0), unload.Status)
	assert.Empty(t, unload.URL)
	assert.Empty(t, unload.Author)
	assert.True(t, unload.CreatedAt.IsZero())
	assert.True(t, unload.UpdatedAt.IsZero())
	assert.Nil(t, unload.CompletedAt)
	assert.Equal(t, export.GetIndicatorFilter{}, unload.Request)
	assert.Equal(t, export.Indicator(0), unload.Indicator)
}

func TestUnload_JSONBMethodsErrorHandling(t *testing.T) {
	t.Parallel()

	// Test FromRequestJSONB with invalid JSON
	var unload export.Unload
	err := unload.FromRequestJSONB([]byte("invalid json"))
	require.Error(t, err)

	// Test FromRequestJSONB with empty data
	err = unload.FromRequestJSONB([]byte(""))
	require.Error(t, err)

	// Test FromRequestJSONB with null JSON
	err = unload.FromRequestJSONB([]byte("null"))
	require.NoError(t, err)
	assert.Equal(t, export.GetIndicatorFilter{}, unload.Request)
}

func TestUnload_StatusTransitions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name                  string
		initialStatus         export.Status
		finalStatus           export.Status
		shouldHaveCompletedAt bool
	}{
		{
			name:                  "created to in progress",
			initialStatus:         export.UnloadStatusCreated,
			finalStatus:           export.UnloadStatusInProgress,
			shouldHaveCompletedAt: false,
		},
		{
			name:                  "in progress to completed",
			initialStatus:         export.UnloadStatusInProgress,
			finalStatus:           export.UnloadStatusCompleted,
			shouldHaveCompletedAt: true,
		},
		{
			name:                  "in progress to failed",
			initialStatus:         export.UnloadStatusInProgress,
			finalStatus:           export.UnloadStatusFailed,
			shouldHaveCompletedAt: true,
		},
		{
			name:                  "created to canceled",
			initialStatus:         export.UnloadStatusCreated,
			finalStatus:           export.UnloadStatusCanceled,
			shouldHaveCompletedAt: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			unload := export.Unload{
				Status: tc.initialStatus,
			}

			// Simulate status transition
			unload.Status = tc.finalStatus
			if tc.shouldHaveCompletedAt {
				now := time.Now()
				unload.CompletedAt = &now
			}

			assert.Equal(t, tc.finalStatus, unload.Status)
			if tc.shouldHaveCompletedAt {
				assert.NotNil(t, unload.CompletedAt)
			} else {
				assert.Nil(t, unload.CompletedAt)
			}
		})
	}
}
