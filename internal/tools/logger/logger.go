package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

// ContextKey is the key used to store logger in context.
type ContextKey string

const LoggerKey ContextKey = "logger"

// InitLogger initializes slog and stores it in the returned context.
func InitLogger(ctx context.Context, isLocal bool) context.Context {
	var handler slog.Handler

	if isLocal {
		// Use text handler for local development (more readable)
		handler = slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	} else {
		// Use JSON handler for production
		handler = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	}

	logger := slog.New(handler)
	return context.WithValue(ctx, LoggerKey, logger)
}

// FromContext retrieves the logger from context or returns default logger.
func FromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(LoggerKey).(*slog.Logger); ok {
		return logger
	}
	// Return default logger if not found in context
	return slog.Default()
}

// Info logs an info level message.
func Info(ctx context.Context, msg string, args ...any) {
	logger := FromContext(ctx)
	logger.InfoContext(ctx, msg, args...)
}

// Infof logs an info level message with format.
func Infof(ctx context.Context, format string, args ...any) {
	logger := FromContext(ctx)
	logger.InfoContext(ctx, fmt.Sprintf(format, args...))
}

// Error logs an error level message.
func Error(ctx context.Context, msg string, args ...any) {
	logger := FromContext(ctx)
	logger.ErrorContext(ctx, msg, args...)
}

// Errorf logs an error level message with format.
func Errorf(ctx context.Context, format string, args ...any) {
	logger := FromContext(ctx)
	logger.ErrorContext(ctx, fmt.Sprintf(format, args...))
}

// Fatal logs an error level message and exits with code 1.
func Fatal(ctx context.Context, msg string, args ...any) {
	logger := FromContext(ctx)
	logger.ErrorContext(ctx, msg, args...)
	os.Exit(1)
}

// Fatalf logs an error level message with format and exits with code 1.
func Fatalf(ctx context.Context, format string, args ...any) {
	logger := FromContext(ctx)
	logger.ErrorContext(ctx, fmt.Sprintf(format, args...))
	os.Exit(1)
}

// Debug logs a debug level message.
func Debug(ctx context.Context, msg string, args ...any) {
	logger := FromContext(ctx)
	logger.DebugContext(ctx, msg, args...)
}

// Debugf logs a debug level message with format.
func Debugf(ctx context.Context, format string, args ...any) {
	logger := FromContext(ctx)
	logger.DebugContext(ctx, fmt.Sprintf(format, args...))
}

// Warn logs a warn level message.
func Warn(ctx context.Context, msg string, args ...any) {
	logger := FromContext(ctx)
	logger.WarnContext(ctx, msg, args...)
}

// Warnf logs a warn level message with format.
func Warnf(ctx context.Context, format string, args ...any) {
	logger := FromContext(ctx)
	logger.WarnContext(ctx, fmt.Sprintf(format, args...))
}

// WithError adds error to structured logging arguments.
func WithError(err error) slog.Attr {
	return slog.Any("error", err)
}

// WithString adds string field to structured logging arguments.
func WithString(key, value string) slog.Attr {
	return slog.String(key, value)
}

// WithInt adds int field to structured logging arguments.
func WithInt(key string, value int) slog.Attr {
	return slog.Int(key, value)
}

// WithBool adds bool field to structured logging arguments.
func WithBool(key string, value bool) slog.Attr {
	return slog.Bool(key, value)
}

// WithInt64 adds int64 field to structured logging arguments.
func WithInt64(key string, value int64) slog.Attr {
	return slog.Int64(key, value)
}
