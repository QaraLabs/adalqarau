package logger_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestInitLogger_Local(t *testing.T) {
	logger.InitLogger(true)

	assert.NotNil(t, logger.Logger)

	// Test that logger is working
	logger.Logger.Info().Msg("Test local logger")

	// Verify logger level can be set
	originalLevel := zerolog.GlobalLevel()
	defer zerolog.SetGlobalLevel(originalLevel)

	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	logger.Logger.Debug().Msg("Debug message")
}

func TestInitLogger_Production(t *testing.T) {
	logger.InitLogger(false)

	assert.NotNil(t, logger.Logger)

	// Test that logger is working
	logger.Logger.Info().Msg("Test production logger")

	// Verify logger level can be set
	originalLevel := zerolog.GlobalLevel()
	defer zerolog.SetGlobalLevel(originalLevel)

	zerolog.SetGlobalLevel(zerolog.WarnLevel)
	logger.Logger.Warn().Msg("Warning message")
}

func TestLogger_Functionality(_ *testing.T) {
	logger.InitLogger(true)

	// Test different log levels
	logger.Logger.Trace().Msg("Trace message")
	logger.Logger.Debug().Msg("Debug message")
	logger.Logger.Info().Msg("Info message")
	logger.Logger.Warn().Msg("Warn message")
	logger.Logger.Error().Msg("Error message")

	// Test structured logging
	logger.Logger.Info().
		Str("key", "value").
		Int("number", 42).
		Bool("flag", true).
		Msg("Structured log message")
}

func TestLogger_WithFields(t *testing.T) {
	logger.InitLogger(false)

	// Test logger with context
	contextLogger := logger.Logger.With().
		Str("component", "test").
		Str("function", "TestLogger_WithFields").
		Logger()

	contextLogger.Info().Msg("Message with context")

	// Verify the logger is still functional
	assert.NotNil(t, contextLogger)
}
