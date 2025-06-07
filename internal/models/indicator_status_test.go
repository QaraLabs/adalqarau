package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestIndicatorStatus_Constants(t *testing.T) {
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
			if int(tc.status) != tc.expected {
				t.Errorf(
					"Expected %s to have value %d, got %d",
					tc.name,
					tc.expected,
					int(tc.status),
				)
			}
		})
	}
}

func TestIndicatorStatus_String(t *testing.T) {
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
			result := tc.status.String()
			if result != tc.expected {
				t.Errorf(
					"Expected %s.String() to return '%s', got '%s'",
					tc.name,
					tc.expected,
					result,
				)
			}
		})
	}
}

func TestUpdateRequest_JSONMarshal(t *testing.T) {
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
	if err != nil {
		t.Errorf("Failed to marshal UpdateRequest: %v", err)
	}

	var unmarshaled models.UpdateRequest
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal marshaled UpdateRequest: %v", err)
	}

	if unmarshaled.Indicator != request.Indicator {
		t.Errorf(
			"Indicator mismatch: expected %v, got %v",
			request.Indicator,
			unmarshaled.Indicator,
		)
	}
	if unmarshaled.IndicatorID != request.IndicatorID {
		t.Errorf(
			"IndicatorID mismatch: expected %d, got %d",
			request.IndicatorID,
			unmarshaled.IndicatorID,
		)
	}
	if unmarshaled.Status != request.Status {
		t.Errorf("Status mismatch: expected %v, got %v", request.Status, unmarshaled.Status)
	}
	if unmarshaled.Login != request.Login {
		t.Errorf("Login mismatch: expected %s, got %s", request.Login, unmarshaled.Login)
	}
	if unmarshaled.Reason == nil || *unmarshaled.Reason != *request.Reason {
		t.Errorf("Reason mismatch: expected %v, got %v", request.Reason, unmarshaled.Reason)
	}
}

func TestUpdateRequest_JSONUnmarshal(t *testing.T) {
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
	if err != nil {
		t.Errorf("Failed to unmarshal UpdateRequest: %v", err)
	}

	if request.Indicator != 1 {
		t.Errorf("Expected Indicator to be 1, got %v", request.Indicator)
	}
	if request.IndicatorID != 12345 {
		t.Errorf("Expected IndicatorID to be 12345, got %d", request.IndicatorID)
	}
	if request.Status != 2 {
		t.Errorf("Expected Status to be 2, got %v", request.Status)
	}
	if request.Login != "testuser" {
		t.Errorf("Expected Login to be 'testuser', got '%s'", request.Login)
	}
	if request.Reason == nil || *request.Reason != "Test reason for update" {
		t.Errorf("Expected Reason to be 'Test reason for update', got %v", request.Reason)
	}
}

func TestGetUpdateRequest(t *testing.T) {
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
}) {
	if result.Indicator != tc.indicator {
		t.Errorf("Expected Indicator to be %v, got %v", tc.indicator, result.Indicator)
	}
	if result.IndicatorID != tc.indicatorID {
		t.Errorf(
			"Expected IndicatorID to be %d, got %d",
			tc.indicatorID,
			result.IndicatorID,
		)
	}
	if result.Status != models.IndicatorStatus(tc.status) {
		t.Errorf(
			"Expected Status to be %v, got %v",
			models.IndicatorStatus(tc.status),
			result.Status,
		)
	}
	if result.Login != tc.login {
		t.Errorf("Expected Login to be '%s', got '%s'", tc.login, result.Login)
	}
	if !result.CreatedAt.Equal(tc.createdAt) {
		t.Errorf("Expected CreatedAt to be %v, got %v", tc.createdAt, result.CreatedAt)
	}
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
}) {
	if tc.expectReason {
		if result.Reason == nil {
			t.Errorf("Expected Reason to be set, got nil")
		} else if *result.Reason != tc.reason {
			t.Errorf("Expected Reason to be '%s', got '%s'", tc.reason, *result.Reason)
		}
	} else {
		if result.Reason != nil {
			t.Errorf("Expected Reason to be nil, got %v", result.Reason)
		}
	}
}

func TestUpdateRequest_NilReason(t *testing.T) {
	jsonData := `{
		"indicator": 1,
		"indicator_id": 12345,
		"status": 2,
		"login": "testuser",
		"created_at": "2023-06-15T10:30:00Z"
	}`

	var request models.UpdateRequest
	err := json.Unmarshal([]byte(jsonData), &request)
	if err != nil {
		t.Errorf("Failed to unmarshal UpdateRequest with nil reason: %v", err)
	}

	if request.Reason != nil {
		t.Errorf("Expected Reason to be nil, got %v", request.Reason)
	}
}
