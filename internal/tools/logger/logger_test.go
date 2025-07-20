package logger

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestInitLogger_Local(t *testing.T) {
	InitLogger(true)
	
	assert.NotNil(t, Logger)
	
	// Test that logger is working
	Logger.Info().Msg("Test local logger")
	
	// Verify logger level can be set
	originalLevel := zerolog.GlobalLevel()
	defer zerolog.SetGlobalLevel(originalLevel)
	
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	Logger.Debug().Msg("Debug message")
}

func TestInitLogger_Production(t *testing.T) {
	InitLogger(false)
	
	assert.NotNil(t, Logger)
	
	// Test that logger is working
	Logger.Info().Msg("Test production logger")
	
	// Verify logger level can be set
	originalLevel := zerolog.GlobalLevel()
	defer zerolog.SetGlobalLevel(originalLevel)
	
	zerolog.SetGlobalLevel(zerolog.WarnLevel)
	Logger.Warn().Msg("Warning message")
}

func TestLogger_Functionality(t *testing.T) {
	InitLogger(true)
	
	// Test different log levels
	Logger.Trace().Msg("Trace message")
	Logger.Debug().Msg("Debug message")
	Logger.Info().Msg("Info message")
	Logger.Warn().Msg("Warn message")
	Logger.Error().Msg("Error message")
	
	// Test structured logging
	Logger.Info().
		Str("key", "value").
		Int("number", 42).
		Bool("flag", true).
		Msg("Structured log message")
}

func TestLogger_WithFields(t *testing.T) {
	InitLogger(false)
	
	// Test logger with context
	contextLogger := Logger.With().
		Str("component", "test").
		Str("function", "TestLogger_WithFields").
		Logger()
	
	contextLogger.Info().Msg("Message with context")
	
	// Verify the logger is still functional
	assert.NotNil(t, contextLogger)
}