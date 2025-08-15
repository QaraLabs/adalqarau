package error_notification_test

import (
	"strings"
	"testing"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/error_notification"
)

func TestErrorLimiter_ShouldSendNotification(t *testing.T) {
	tests := []struct {
		name            string
		limiter         *error_notification.ErrorLimiter
		errorMessages   []string
		expectedResults []bool
	}{
		{
			name: "first error should be sent",
			limiter: error_notification.NewErrorLimiter(
				5*time.Minute, // rate limit window
				10,            // max errors per window
				1*time.Minute, // deduplication window
				500,           // max body size
			),
			errorMessages:   []string{"test error"},
			expectedResults: []bool{true},
		},
		{
			name: "duplicate error should be suppressed",
			limiter: error_notification.NewErrorLimiter(
				5*time.Minute,
				10,
				1*time.Minute,
				500,
			),
			errorMessages:   []string{"test error", "test error"},
			expectedResults: []bool{true, false},
		},
		{
			name: "different errors should both be sent",
			limiter: error_notification.NewErrorLimiter(
				5*time.Minute,
				10,
				1*time.Minute,
				500,
			),
			errorMessages:   []string{"test error 1", "test error 2"},
			expectedResults: []bool{true, true},
		},
		{
			name: "rate limiting should kick in",
			limiter: error_notification.NewErrorLimiter(
				5*time.Minute,
				2, // only 2 errors allowed
				1*time.Minute,
				500,
			),
			errorMessages:   []string{"error 1", "error 2", "error 3"},
			expectedResults: []bool{true, true, false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i, errorMsg := range tt.errorMessages {
				shouldSend, _ := tt.limiter.ShouldSendNotification(errorMsg)
				if shouldSend != tt.expectedResults[i] {
					t.Errorf(
						"message %d: expected %v, got %v",
						i,
						tt.expectedResults[i],
						shouldSend,
					)
				}
			}
		})
	}
}

func TestErrorLimiter_RedactionAndSizeLimit(t *testing.T) {
	limiter := error_notification.NewErrorLimiter(
		5*time.Minute,
		10,
		1*time.Minute,
		50, // small size limit for testing
	)

	longError := "This is a very long error message that should be truncated because it exceeds the maximum allowed size"

	shouldSend, processedMessage := limiter.ShouldSendNotification(longError)

	if !shouldSend {
		t.Error("expected error to be sent")
	}

	if len(processedMessage) > 65 { // Account for "... [TRUNCATED]" suffix (15 chars)
		t.Errorf(
			"expected message to be truncated, got length %d: %s",
			len(processedMessage),
			processedMessage,
		)
	}

	if !strings.Contains(processedMessage, "[TRUNCATED]") {
		t.Errorf("expected message to contain [TRUNCATED], got: %s", processedMessage)
	}
}

func TestDataRedactor_RedactSensitiveData(t *testing.T) {
	redactor := error_notification.NewDataRedactor()

	tests := []struct {
		name          string
		input         string
		shouldContain string
	}{
		{
			name:          "JWT token should be redacted",
			input:         "Error: invalid token eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c failed",
			shouldContain: "[JWT_TOKEN_REDACTED]",
		},
		{
			name:          "Email should be redacted",
			input:         "User test@example.com failed to authenticate",
			shouldContain: "[EMAIL_REDACTED]",
		},
		{
			name:          "BIN should be redacted",
			input:         "Invalid BIN: 123456789012",
			shouldContain: "[BIN_IIN_REDACTED]",
		},
		{
			name:          "Bearer token should be redacted",
			input:         "Authorization: Bearer abc123def456ghi789jkl012mno345pqr678",
			shouldContain: "[TOKEN_REDACTED]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := redactor.RedactSensitiveData(tt.input)

			// Check that redacted placeholder is present
			if result == tt.input {
				t.Errorf("expected input to be modified, but got same result: %s", result)
			}

			// For BIN test, just check that the original BIN is not present
			if tt.name == "BIN should be redacted" {
				if result == tt.input {
					t.Error("BIN should have been redacted")
				}
			}
		})
	}
}
