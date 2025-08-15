package logger_test

import (
	"log/slog"
	"testing"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/stretchr/testify/assert"
)

func TestInitLogger_Local(t *testing.T) {
	ctx := t.Context()
	ctx = logger.InitLogger(ctx, true)

	// Verify logger is stored in context
	slogLogger := logger.FromContext(ctx)
	assert.NotNil(t, slogLogger)

	// Test that logger is working
	logger.Info(ctx, "Test local logger")
}

func TestInitLogger_Production(t *testing.T) {
	ctx := t.Context()
	ctx = logger.InitLogger(ctx, false)

	// Verify logger is stored in context
	slogLogger := logger.FromContext(ctx)
	assert.NotNil(t, slogLogger)

	// Test that logger is working
	logger.Info(ctx, "Test production logger")
}

func TestFromContext_WithLogger(t *testing.T) {
	ctx := t.Context()
	ctx = logger.InitLogger(ctx, true)

	retrievedLogger := logger.FromContext(ctx)
	assert.NotNil(t, retrievedLogger)
	assert.IsType(t, &slog.Logger{}, retrievedLogger)
}

func TestFromContext_WithoutLogger(t *testing.T) {
	ctx := t.Context()

	// Should return default logger when not in context
	retrievedLogger := logger.FromContext(ctx)
	assert.NotNil(t, retrievedLogger)
	assert.IsType(t, &slog.Logger{}, retrievedLogger)
}

func TestLogger_InfoMethods(t *testing.T) {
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
	ctx := t.Context()
	ctx = logger.InitLogger(ctx, true)

	// Test Debug
	logger.Debug(ctx, "Debug message")

	// Test Debugf
	logger.Debugf(ctx, "Debug message with format: %s", "test")
}

func TestLogger_WarnMethods(t *testing.T) {
	ctx := t.Context()
	ctx = logger.InitLogger(ctx, true)

	// Test Warn
	logger.Warn(ctx, "Warn message")

	// Test Warnf
	logger.Warnf(ctx, "Warn message with format: %s", "test")
}

func TestLogger_StructuredFields(t *testing.T) {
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
	// Test behavior when context doesn't have logger
	ctx := t.Context()

	// Should not panic and should use default logger
	logger.Info(ctx, "Message without logger in context")
	logger.Errorf(ctx, "Error without logger in context: %s", "test")
}
