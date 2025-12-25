package common_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIndicatorStatus_Constants(t *testing.T) {
	t.Parallel()

	testCases := []struct {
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
		status   common.IndicatorStatus
		expected string
	}{
		{"UndefinedStatus", common.UndefinedStatus, "Не определен"},
		{"InReview", common.InReview, "На рассмотрении"},
		{"InProgress", common.InProgress, "В работе"},
		{"Done", common.Done, "Завершено"},
		{"Cancelled", common.Cancelled, "Отменено"},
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

	testCases := []struct {
		name             string
		indicator        export.Indicator
		indicatorID      int64
		status           int
		login            string
		createdAt        time.Time
		reason           string
		assignedTo       string
		expectReason     bool
		expectAssignedTo bool
	}{
		{
			name:             "With reason and assignedTo",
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
		{
			name:             "Without reason (empty string)",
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

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result := common.GetUpdateRequest(
				tc.indicator,
				tc.indicatorID,
				tc.status,
				tc.login,
				tc.createdAt,
				tc.reason,
				tc.assignedTo,
			)

			assertBasicFields(t, result, tc)
			assertReasonField(t, result, tc)
			assertAssignedToField(t, result, tc)
		})
	}
}

type testCase struct {
	name             string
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

func assertBasicFields(t *testing.T, result common.UpdateRequest, tc testCase) {
	assert.Equal(t, tc.indicator, result.Indicator)
	assert.Equal(t, tc.indicatorID, result.IndicatorID)
	assert.Equal(t, common.IndicatorStatus(tc.status), result.Status)
	assert.Equal(t, tc.login, result.Login)
	assert.True(t, result.CreatedAt.Equal(tc.createdAt))
}

func assertReasonField(t *testing.T, result common.UpdateRequest, tc testCase) {
	if tc.expectReason {
		require.NotNil(t, result.Reason)
		assert.Equal(t, tc.reason, *result.Reason)
	} else {
		assert.Nil(t, result.Reason)
	}
}

func assertAssignedToField(t *testing.T, result common.UpdateRequest, tc testCase) {
	if tc.expectAssignedTo {
		require.NotNil(t, result.AssignedTo)
		assert.Equal(t, tc.assignedTo, *result.AssignedTo)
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
