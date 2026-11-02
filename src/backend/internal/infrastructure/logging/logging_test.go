package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLoggerSelectsFormatAndLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		isLocal   bool
		wantDebug bool
		wantLine  string
	}{
		{name: "production writes JSON at info", wantLine: `"msg":"hello"`},
		{name: "local writes text at debug", isLocal: true, wantDebug: true, wantLine: "msg=hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var output bytes.Buffer
			logger := newLogger(&output, tt.isLocal)

			logger.DebugContext(t.Context(), "debug line")
			logger.InfoContext(t.Context(), "hello", slog.String("key", "value"))

			assert.Equal(t, tt.wantDebug, strings.Contains(output.String(), "debug line"))
			assert.Contains(t, output.String(), tt.wantLine)
			assert.Contains(t, output.String(), "logger.Info")
		})
	}
}

// logFixture sends one record through the production JSON logger and decodes it.
func logFixture(t *testing.T, write func(*slog.Logger)) map[string]any {
	t.Helper()
	var output bytes.Buffer
	write(newLogger(&output, false))
	var record map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &record), output.String())
	return record
}

func TestDefaultOperationMatchesLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		level slog.Level
		want  string
	}{
		{name: "info", level: slog.LevelInfo, want: "logger.Info"},
		{name: "warn", level: slog.LevelWarn, want: "logger.Warn"},
		{name: "error", level: slog.LevelError, want: "logger.Error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			record := logFixture(t, func(logger *slog.Logger) {
				logger.Log(t.Context(), tt.level, "message")
			})
			assert.Equal(t, tt.want, record[operationKey])
		})
	}
}

func TestExplicitOperationIsKept(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		write func(context.Context, *slog.Logger)
	}{
		{name: "attribute", write: func(ctx context.Context, logger *slog.Logger) {
			logger.InfoContext(ctx, "message", slog.String(operationKey, "custom"))
		}},
		{name: "key and value", write: func(ctx context.Context, logger *slog.Logger) {
			logger.InfoContext(ctx, "message", operationKey, "custom")
		}},
		{name: "derived logger", write: func(ctx context.Context, logger *slog.Logger) {
			logger.With(operationKey, "custom").InfoContext(ctx, "message")
		}},
		{name: "helper", write: func(ctx context.Context, logger *slog.Logger) {
			logger.InfoContext(ctx, "message", WithOperation("custom"))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var output bytes.Buffer
			tt.write(t.Context(), newLogger(&output, false))
			assert.Equal(t, 1, strings.Count(output.String(), `"operation":`), output.String())
			assert.Contains(t, output.String(), `"operation":"custom"`)
		})
	}
}

func TestWithGroupDoesNotNestDefaultOperation(t *testing.T) {
	t.Parallel()

	record := logFixture(t, func(logger *slog.Logger) {
		logger.WithGroup("group").InfoContext(t.Context(), "message", slog.String("key", "value"))
	})
	assert.NotContains(t, record, operationKey)
	assert.Equal(t, map[string]any{"key": "value"}, record["group"])
}

func TestWithErrorWritesTheErrorText(t *testing.T) {
	t.Parallel()

	wrapped := fmt.Errorf("load: %w", errors.New("boom"))
	record := logFixture(t, func(logger *slog.Logger) {
		logger.ErrorContext(t.Context(), "failed", WithError(wrapped))
	})
	assert.Equal(t, "load: boom", record["error"])
}

func TestRequiredRejectsNil(t *testing.T) {
	t.Parallel()

	assert.Panics(t, func() { Required(nil) })
	logger := slog.New(slog.DiscardHandler)
	assert.Same(t, logger, Required(logger))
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
			assert.Equal(t, tt.expected, ScrubPII(tt.input))
		})
	}
}

func TestLoggerHelpers(t *testing.T) {
	t.Parallel()

	opAttr := WithOperation("user_login")
	assert.Equal(t, "operation", opAttr.Key)
	assert.Equal(t, "user_login", opAttr.Value.String())

	userAttr := WithUserID("user-456")
	assert.Equal(t, "user_id", userAttr.Key)
	assert.Equal(t, "user-456", userAttr.Value.String())

	emptyUserAttr := WithUserID("")
	assert.Equal(t, "user_id", emptyUserAttr.Key)
	assert.Equal(t, "anonymous", emptyUserAttr.Value.String())

	emailAttr := WithUserEmail("test@example.com")
	assert.Equal(t, "user_email", emailAttr.Key)
	assert.Equal(t, "[EMAIL_REDACTED]", emailAttr.Value.String())

	sessionAttr := WithSessionID("session-789")
	assert.Equal(t, "session_id", sessionAttr.Key)
	assert.Equal(t, "session-789", sessionAttr.Value.String())

	safeAttr := WithSafeString("data", "Email: test@example.com")
	assert.Equal(t, "data", safeAttr.Key)
	assert.Equal(t, "Email: [EMAIL_REDACTED]", safeAttr.Value.String())
}
