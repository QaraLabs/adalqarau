package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIndicatorStatus_Constants(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		status   models.IndicatorStatus
		expected int
	}{
		{"UndefinedStatus", models.UndefinedStatus, 0},
		{"InReview", models.InReview, 1},
		{"InProgress", models.InProgress, 2},
		{"Done", models.Done, 3},
		{"Cancelled", models.Cancelled, 4},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, int(tc.status))
		})
	}
}

func TestIndicatorStatus_String(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		status   models.IndicatorStatus
		expected string
	}{
		{"UndefinedStatus", models.UndefinedStatus, "Не определен"},
		{"InReview", models.InReview, "На рассмотрении"},
		{"InProgress", models.InProgress, "В работе"},
		{"Done", models.Done, "Завершено"},
		{"Cancelled", models.Cancelled, "Отменено"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result := tc.status.String()
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestUpdateRequest_JSONMarshal(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2023, 6, 15, 10, 30, 0, 0, time.UTC)
	reason := "Test reason for update"

	request := models.UpdateRequest{
		Indicator:   models.IndicatorContractDiff,
		IndicatorID: 12345,
		Status:      models.InProgress,
		Login:       "testuser",
		CreatedAt:   createdAt,
		Reason:      &reason,
	}

	jsonData, err := json.Marshal(request)
	require.NoError(t, err)

	var unmarshaled models.UpdateRequest
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, request.Indicator, unmarshaled.Indicator)
	assert.Equal(t, request.IndicatorID, unmarshaled.IndicatorID)
	assert.Equal(t, request.Status, unmarshaled.Status)
	assert.Equal(t, request.Login, unmarshaled.Login)
	assert.Equal(t, request.Reason, unmarshaled.Reason)
}

func TestUpdateRequest_JSONUnmarshal(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"indicator": 1,
		"indicator_id": 12345,
		"status": 2,
		"login": "testuser",
		"created_at": "2023-06-15T10:30:00Z",
		"reason": "Test reason for update"
	}`

	var request models.UpdateRequest
	err := json.Unmarshal([]byte(jsonData), &request)
	require.NoError(t, err)

	createdAt, _ := time.Parse(time.RFC3339, "2023-06-15T10:30:00Z")
	reason := "Test reason for update"
	expected := models.UpdateRequest{
		Indicator:   1,
		IndicatorID: 12345,
		Status:      2,
		Login:       "testuser",
		CreatedAt:   createdAt,
		Reason:      &reason,
	}

	assert.Equal(t, expected, request)
}

func TestGetUpdateRequest(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2023, 6, 15, 10, 30, 0, 0, time.UTC)

	testCases := []struct {
		name         string
		indicator    models.Indicator
		indicatorID  int64
		status       int
		login        string
		createdAt    time.Time
		reason       string
		expectReason bool
	}{
		{
			name:         "With reason",
			indicator:    models.IndicatorContractDiff,
			indicatorID:  12345,
			status:       2,
			login:        "testuser",
			createdAt:    createdAt,
			reason:       "Test reason",
			expectReason: true,
		},
		{
			name:         "Without reason (empty string)",
			indicator:    models.IndicatorCustomerSupplierPairs,
			indicatorID:  67890,
			status:       1,
			login:        "anotheruser",
			createdAt:    createdAt,
			reason:       "",
			expectReason: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result := models.GetUpdateRequest(
				tc.indicator,
				tc.indicatorID,
				tc.status,
				tc.login,
				tc.createdAt,
				tc.reason,
			)

			assertBasicFields(t, result, tc)
			assertReasonField(t, result, tc)
		})
	}
}

func assertBasicFields(t *testing.T, result models.UpdateRequest, tc struct {
	name         string
	indicator    models.Indicator
	indicatorID  int64
	status       int
	login        string
	createdAt    time.Time
	reason       string
	expectReason bool
},
) {
	assert.Equal(t, tc.indicator, result.Indicator)
	assert.Equal(t, tc.indicatorID, result.IndicatorID)
	assert.Equal(t, models.IndicatorStatus(tc.status), result.Status)
	assert.Equal(t, tc.login, result.Login)
	assert.True(t, result.CreatedAt.Equal(tc.createdAt))
}

func assertReasonField(t *testing.T, result models.UpdateRequest, tc struct {
	name         string
	indicator    models.Indicator
	indicatorID  int64
	status       int
	login        string
	createdAt    time.Time
	reason       string
	expectReason bool
},
) {
	if tc.expectReason {
		require.NotNil(t, result.Reason)
		assert.Equal(t, tc.reason, *result.Reason)
	} else {
		assert.Nil(t, result.Reason)
	}
}

func TestUpdateRequest_NilReason(t *testing.T) {
	t.Parallel()

	jsonData := `{
		"indicator": 1,
		"indicator_id": 12345,
		"status": 2,
		"login": "testuser",
		"created_at": "2023-06-15T10:30:00Z"
	}`

	var request models.UpdateRequest
	err := json.Unmarshal([]byte(jsonData), &request)
	require.NoError(t, err)

	createdAt, _ := time.Parse(time.RFC3339, "2023-06-15T10:30:00Z")
	expected := models.UpdateRequest{
		Indicator:   1,
		IndicatorID: 12345,
		Status:      2,
		Login:       "testuser",
		CreatedAt:   createdAt,
		Reason:      nil,
	}

	assert.Equal(t, expected, request)
}
