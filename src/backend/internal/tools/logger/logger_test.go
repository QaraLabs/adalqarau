package logger_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"github.com/stretchr/testify/assert"
)

func TestLogger_InfoMethods(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctx = logger.InitLogger(ctx, true)

	// Test Info
	logger.Info(ctx, "Info message")

	// Test Infof
	logger.Infof(ctx, "Info message with format: %s", "test")

	// Test Info with structured fields
	logger.Info(ctx, "Structured info",
		logger.WithString("key", "value"),
		logger.WithInt("number", 42),
		logger.WithBool("flag", true))
}

func TestLogger_ErrorMethods(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctx = logger.InitLogger(ctx, true)

	// Test Error
	logger.Error(ctx, "Error message")

	// Test Errorf
	logger.Errorf(ctx, "Error message with format: %s", "test")

	// Test Error with structured fields
	logger.Error(ctx, "Structured error",
		logger.WithString("component", "test"),
		logger.WithError(assert.AnError))
}

func TestLogger_DebugMethods(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctx = logger.InitLogger(ctx, true)

	// Test Debug
	logger.Debug(ctx, "Debug message")

	// Test Debugf
	logger.Debugf(ctx, "Debug message with format: %s", "test")
}

func TestLogger_WarnMethods(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctx = logger.InitLogger(ctx, true)

	// Test Warn
	logger.Warn(ctx, "Warn message")

	// Test Warnf
	logger.Warnf(ctx, "Warn message with format: %s", "test")
}

func TestLogger_StructuredFields(t *testing.T) {
	t.Parallel()
	ctx := logger.InitLogger(t.Context(), true)

	// Test structured logging with actual call to verify context works
	logger.Info(ctx, "Test message", logger.WithString("test_key", "test_value"))

	// Test structured logging helpers
	stringAttr := logger.WithString("key", "value")
	assert.Equal(t, "key", stringAttr.Key)
	assert.Equal(t, "value", stringAttr.Value.String())

	intAttr := logger.WithInt("number", 42)
	assert.Equal(t, "number", intAttr.Key)
	assert.Equal(t, int64(42), intAttr.Value.Int64())

	boolAttr := logger.WithBool("flag", true)
	assert.Equal(t, "flag", boolAttr.Key)
	assert.True(t, boolAttr.Value.Bool())

	errorAttr := logger.WithError(assert.AnError)
	assert.Equal(t, "error", errorAttr.Key)
}

func TestLogger_WithoutContext(t *testing.T) {
	t.Parallel()
	// Test behavior when context doesn't have logger
	ctx := t.Context()

	// Should not panic and should use default logger
	logger.Info(ctx, "Message without logger in context")
	logger.Errorf(ctx, "Error without logger in context: %s", "test")
}

func TestScrubPII(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "email scrubbing",
			input:    "User email is john.doe@example.com",
			expected: "User email is [EMAIL_REDACTED]",
		},
		{
			name:     "token scrubbing",
			input:    "Bearer token: abc123def456",
			expected: "Bearer token: [TOKEN_REDACTED]",
		},
		{
			name:     "password scrubbing",
			input:    "password=mySecretPassword123",
			expected: "password: [TOKEN_REDACTED]",
		},
		{
			name:     "BIN scrubbing",
			input:    "Business ID: 123456789012",
			expected: "Business ID: [BIN_REDACTED]",
		},
		{
			name:     "phone scrubbing",
			input:    "Call me at +1-555-123-4567",
			expected: "Call me at [PHONE_REDACTED]",
		},
		{
			name:     "credit card scrubbing",
			input:    "Card number: 1234 5678 9012 3456",
			expected: "Card number: [CARD_REDACTED]",
		},
		{
			name:     "multiple PII types",
			input:    "Email: test@example.com, Phone: +1-555-1234, BIN: 123456789012",
			expected: "Email: [EMAIL_REDACTED], Phone: [PHONE_REDACTED], BIN: [BIN_REDACTED]",
		},
		{
			name:     "no PII",
			input:    "This is a normal log message",
			expected: "This is a normal log message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := logger.ScrubPII(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestScrubPIIValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    any
		expected any
	}{
		{
			name:     "string with PII",
			input:    "Email: test@example.com",
			expected: "Email: [EMAIL_REDACTED]",
		},
		{
			name:     "non-string value",
			input:    42,
			expected: 42,
		},
		{
			name:     "nil value",
			input:    nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := logger.ScrubPIIValue(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestLoggerHelpers(t *testing.T) {
	t.Parallel()

	// Test WithOperation
	opAttr := logger.WithOperation("user_login")
	assert.Equal(t, "operation", opAttr.Key)
	assert.Equal(t, "user_login", opAttr.Value.String())

	// Test WithRequestID
	reqAttr := logger.WithRequestID("req-123")
	assert.Equal(t, "request_id", reqAttr.Key)
	assert.Equal(t, "req-123", reqAttr.Value.String())

	// Test WithUserID with value
	userAttr := logger.WithUserID("user-456")
	assert.Equal(t, "user_id", userAttr.Key)
	assert.Equal(t, "user-456", userAttr.Value.String())

	// Test WithUserID with empty value
	emptyUserAttr := logger.WithUserID("")
	assert.Equal(t, "user_id", emptyUserAttr.Key)
	assert.Equal(t, "anonymous", emptyUserAttr.Value.String())

	// Test WithUserEmail
	emailAttr := logger.WithUserEmail("test@example.com")
	assert.Equal(t, "user_email", emailAttr.Key)
	assert.Equal(t, "[EMAIL_REDACTED]", emailAttr.Value.String())

	// Test WithSessionID
	sessionAttr := logger.WithSessionID("session-789")
	assert.Equal(t, "session_id", sessionAttr.Key)
	assert.Equal(t, "session-789", sessionAttr.Value.String())

	// Test WithCorrelationID
	corrAttr := logger.WithCorrelationID("corr-abc")
	assert.Equal(t, "correlation_id", corrAttr.Key)
	assert.Equal(t, "corr-abc", corrAttr.Value.String())

	// Test WithSafeString
	safeAttr := logger.WithSafeString("data", "Email: test@example.com")
	assert.Equal(t, "data", safeAttr.Key)
	assert.Equal(t, "Email: [EMAIL_REDACTED]", safeAttr.Value.String())
}

func TestLoggingPolicy(t *testing.T) {
	t.Parallel()

	policy := logger.DefaultLoggingPolicy()

	// Test default values
	assert.True(t, policy.ScrubEnabled)
	assert.Contains(t, policy.AllowedFields, "operation")
	assert.Contains(t, policy.AllowedFields, "request_id")
	assert.Contains(t, policy.SensitiveFields, "password")
	assert.Contains(t, policy.SensitiveFields, "email")

	// Test IsSensitiveField
	assert.True(t, policy.IsSensitiveField("password"))
	assert.True(t, policy.IsSensitiveField("user_email"))
	assert.True(t, policy.IsSensitiveField("SECRET_KEY"))
	assert.False(t, policy.IsSensitiveField("operation"))

	// Test IsAllowedField
	assert.True(t, policy.IsAllowedField("operation"))
	assert.True(t, policy.IsAllowedField("REQUEST_ID"))
	assert.False(t, policy.IsAllowedField("password"))
}

func TestSafeLoggingMethods(t *testing.T) {
	t.Parallel()

	ctx := logger.InitLogger(t.Context(), true)

	// Test SafeInfo - should not panic
	logger.SafeInfo(ctx, "User email: test@example.com", "user_id", "123")

	// Test SafeError - should not panic
	logger.SafeError(ctx, "Failed to authenticate: token=abc123", "operation", "login")

	// Test SafeDebug - should not panic
	logger.SafeDebug(ctx, "Debug info with BIN: 123456789012", "trace_id", "xyz")

	// Test SafeWarn - should not panic
	logger.SafeWarn(ctx, "Warning: suspicious activity from +1-555-1234", "severity", "medium")
}
