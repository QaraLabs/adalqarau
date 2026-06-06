package common_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIndicatorStatus_Constants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		status   common.IndicatorStatus
		expected int
	}{
		{"UndefinedStatus", common.UndefinedStatus, 0},
		{"InReview", common.InReview, 1},
		{"InProgress", common.InProgress, 2},
		{"Done", common.Done, 3},
		{"Cancelled", common.Cancelled, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, int(tt.status))
		})
	}
}

func TestIndicatorStatus_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		status   common.IndicatorStatus
		expected string
	}{
		{"UndefinedStatus", common.UndefinedStatus, "Не определен"},
		{"InReview", common.InReview, "На рассмотрении"},
		{"InProgress", common.InProgress, "В работе"},
		{"Done", common.Done, "Завершено"},
		{"Cancelled", common.Cancelled, "Отменено"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := tt.status.String()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUpdateRequest_JSONMarshal(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2023, 6, 15, 10, 30, 0, 0, time.UTC)
	reason := "Test reason for update"

	request := common.UpdateRequest{
		Indicator:   export.IndicatorContractDiff,
		IndicatorID: 12345,
		Status:      common.InProgress,
		Login:       "testuser",
		CreatedAt:   createdAt,
		Reason:      &reason,
	}

	jsonData, err := json.Marshal(request)
	require.NoError(t, err)

	var unmarshaled common.UpdateRequest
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

	var request common.UpdateRequest
	err := json.Unmarshal([]byte(jsonData), &request)
	require.NoError(t, err)

	createdAt, _ := time.Parse(time.RFC3339, "2023-06-15T10:30:00Z")
	reason := "Test reason for update"
	expected := common.UpdateRequest{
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

	tests := map[string]testCase{
		"With reason and assignedTo": {
			indicator:        export.IndicatorContractDiff,
			indicatorID:      12345,
			status:           2,
			login:            "testuser",
			createdAt:        createdAt,
			reason:           "Test reason",
			assignedTo:       "assignee",
			expectReason:     true,
			expectAssignedTo: true,
		},
		"Without reason (empty string)": {
			indicator:        export.IndicatorCustomerSupplierPairs,
			indicatorID:      67890,
			status:           1,
			login:            "anotheruser",
			createdAt:        createdAt,
			reason:           "",
			assignedTo:       "",
			expectReason:     false,
			expectAssignedTo: false,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			result := common.GetUpdateRequest(
				tt.indicator,
				tt.indicatorID,
				tt.status,
				tt.login,
				tt.createdAt,
				tt.reason,
				tt.assignedTo,
			)

			assertBasicFields(t, result, tt)
			assertReasonField(t, result, tt)
			assertAssignedToField(t, result, tt)
		})
	}
}

type testCase struct {
	indicator        export.Indicator
	indicatorID      int64
	status           int
	login            string
	createdAt        time.Time
	reason           string
	assignedTo       string
	expectReason     bool
	expectAssignedTo bool
}

func assertBasicFields(t *testing.T, result common.UpdateRequest, tt testCase) {
	assert.Equal(t, tt.indicator, result.Indicator)
	assert.Equal(t, tt.indicatorID, result.IndicatorID)
	assert.Equal(t, common.IndicatorStatus(tt.status), result.Status)
	assert.Equal(t, tt.login, result.Login)
	assert.True(t, result.CreatedAt.Equal(tt.createdAt))
}

func assertReasonField(t *testing.T, result common.UpdateRequest, tt testCase) {
	if tt.expectReason {
		require.NotNil(t, result.Reason)
		assert.Equal(t, tt.reason, *result.Reason)
	} else {
		assert.Nil(t, result.Reason)
	}
}

func assertAssignedToField(t *testing.T, result common.UpdateRequest, tt testCase) {
	if tt.expectAssignedTo {
		require.NotNil(t, result.AssignedTo)
		assert.Equal(t, tt.assignedTo, *result.AssignedTo)
	} else {
		assert.Nil(t, result.AssignedTo)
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

	var request common.UpdateRequest
	err := json.Unmarshal([]byte(jsonData), &request)
	require.NoError(t, err)

	createdAt, _ := time.Parse(time.RFC3339, "2023-06-15T10:30:00Z")
	expected := common.UpdateRequest{
		Indicator:   1,
		IndicatorID: 12345,
		Status:      2,
		Login:       "testuser",
		CreatedAt:   createdAt,
		Reason:      nil,
	}

	assert.Equal(t, expected, request)
}
