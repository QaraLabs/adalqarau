package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strings"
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

// fromContext retrieves the logger from context or returns default logger.
func fromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(LoggerKey).(*slog.Logger); ok {
		return logger
	}
	// Return default logger if not found in context
	return slog.Default()
}

// Info logs an info level message.
func Info(ctx context.Context, msg string, args ...any) {
	logger := fromContext(ctx)
	logger.InfoContext(ctx, msg, args...)
}

// Infof logs an info level message with format.
func Infof(ctx context.Context, format string, args ...any) {
	logger := fromContext(ctx)
	logger.InfoContext(ctx, fmt.Sprintf(format, args...))
}

// Error logs an error level message.
func Error(ctx context.Context, msg string, args ...any) {
	logger := fromContext(ctx)
	logger.ErrorContext(ctx, msg, args...)
}

// Errorf logs an error level message with format.
func Errorf(ctx context.Context, format string, args ...any) {
	logger := fromContext(ctx)
	logger.ErrorContext(ctx, fmt.Sprintf(format, args...))
}

// Fatal logs an error level message and exits with code 1.
func Fatal(ctx context.Context, msg string, args ...any) {
	logger := fromContext(ctx)
	logger.ErrorContext(ctx, msg, args...)
	os.Exit(1)
}

// Fatalf logs an error level message with format and exits with code 1.
func Fatalf(ctx context.Context, format string, args ...any) {
	logger := fromContext(ctx)
	logger.ErrorContext(ctx, fmt.Sprintf(format, args...))
	os.Exit(1)
}

// Debug logs a debug level message.
func Debug(ctx context.Context, msg string, args ...any) {
	logger := fromContext(ctx)
	logger.DebugContext(ctx, msg, args...)
}

// Debugf logs a debug level message with format.
func Debugf(ctx context.Context, format string, args ...any) {
	logger := fromContext(ctx)
	logger.DebugContext(ctx, fmt.Sprintf(format, args...))
}

// Warn logs a warn level message.
func Warn(ctx context.Context, msg string, args ...any) {
	logger := fromContext(ctx)
	logger.WarnContext(ctx, msg, args...)
}

// Warnf logs a warn level message with format.
func Warnf(ctx context.Context, format string, args ...any) {
	logger := fromContext(ctx)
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

// PII Scrubbing patterns - improved and compiled once for performance.
var (
	emailPattern = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	tokenPattern = regexp.MustCompile(
		`(?i)(token|key|secret|password|auth)["\s]*[:=]["\s]*[a-zA-Z0-9+/=]{8,}`,
	)
	binPattern   = regexp.MustCompile(`\b\d{12}\b`) // 12-digit BIN numbers
	phonePattern = regexp.MustCompile(`\+?\d{1,4}[-.\s]?\(?\d{1,4}\)?[-.\s]?\d{1,4}[-.\s]?\d{1,9}`)
	cardPattern  = regexp.MustCompile(`\b\d{4}[-\s]?\d{4}[-\s]?\d{4}[-\s]?\d{4}\b`)
	jwtPattern   = regexp.MustCompile(`\b[A-Za-z0-9\-_=]+\.[A-Za-z0-9\-_=]+\.[A-Za-z0-9\-_=]+\b`)
)

// ScrubPII removes personally identifiable information from a string for safe logging.
// This includes emails, tokens, BINs, phone numbers, credit card numbers, and JWTs.
func ScrubPII(input string) string {
	result := input

	// Replace emails
	result = emailPattern.ReplaceAllString(result, "[EMAIL_REDACTED]")

	// Replace JWT tokens first (more specific)
	result = jwtPattern.ReplaceAllString(result, "[JWT_REDACTED]")

	// Replace other tokens/secrets
	result = tokenPattern.ReplaceAllString(result, "$1: [TOKEN_REDACTED]")

	// Replace credit card numbers
	result = cardPattern.ReplaceAllString(result, "[CARD_REDACTED]")

	// Replace BIN numbers
	result = binPattern.ReplaceAllString(result, "[BIN_REDACTED]")

	// Replace phone numbers
	result = phonePattern.ReplaceAllString(result, "[PHONE_REDACTED]")

	return result
}

// ScrubPIIValue safely handles scrubbing of any values.
func ScrubPIIValue(value any) any {
	if str, ok := value.(string); ok {
		return ScrubPII(str)
	}
	return value
}

// WithSafeString adds a string field after scrubbing PII.
func WithSafeString(key, value string) slog.Attr {
	return slog.String(key, ScrubPII(value))
}

// WithOperation adds operation field for consistent logging.
func WithOperation(operation string) slog.Attr {
	return slog.String("operation", operation)
}

// WithRequestID adds request_id field for request tracing.
func WithRequestID(requestID string) slog.Attr {
	return slog.String("request_id", requestID)
}

// WithUserID adds user_id field for user context (safely handles empty values).
func WithUserID(userID string) slog.Attr {
	if userID == "" {
		return slog.String("user_id", "anonymous")
	}
	return slog.String("user_id", userID)
}

// WithUserEmail adds user email field after scrubbing for compliance.
func WithUserEmail(email string) slog.Attr {
	return slog.String("user_email", ScrubPII(email))
}

// WithSessionID adds session_id field for session tracking.
func WithSessionID(sessionID string) slog.Attr {
	return slog.String("session_id", sessionID)
}

// WithCorrelationID adds correlation_id field for distributed tracing.
func WithCorrelationID(correlationID string) slog.Attr {
	return slog.String("correlation_id", correlationID)
}

// LoggingPolicy defines what should and should not be logged.
// This helps ensure compliance and prevents accidental PII leakage.
type LoggingPolicy struct {
	// AllowedFields defines fields that are safe to log
	AllowedFields []string
	// SensitiveFields defines fields that should be scrubbed or excluded
	SensitiveFields []string
	// ScrubEnabled controls whether PII scrubbing is active
	ScrubEnabled bool
}

// DefaultLoggingPolicy returns a sensible default logging policy.
func DefaultLoggingPolicy() *LoggingPolicy {
	return &LoggingPolicy{
		AllowedFields: []string{
			"operation", "request_id", "user_id", "session_id", "correlation_id",
			"method", "path", "status_code", "duration", "timestamp",
			"service", "version", "environment", "host",
		},
		SensitiveFields: []string{
			"password", "token", "secret", "key", "email", "phone", "bin",
			"credit_card", "ssn", "passport", "auth_header", "cookie",
		},
		ScrubEnabled: true,
	}
}

// IsSensitiveField checks if a field name is considered sensitive.
func (p *LoggingPolicy) IsSensitiveField(fieldName string) bool {
	fieldLower := strings.ToLower(fieldName)
	for _, sensitive := range p.SensitiveFields {
		if strings.Contains(fieldLower, strings.ToLower(sensitive)) {
			return true
		}
	}
	return false
}

// IsAllowedField checks if a field name is in the allowed list.
func (p *LoggingPolicy) IsAllowedField(fieldName string) bool {
	fieldLower := strings.ToLower(fieldName)
	for _, allowed := range p.AllowedFields {
		if strings.ToLower(allowed) == fieldLower {
			return true
		}
	}
	return false
}

// SafeInfo logs an info message with PII scrubbing applied.
func SafeInfo(ctx context.Context, msg string, args ...any) {
	scrubbedArgs := make([]any, len(args))
	for i, arg := range args {
		scrubbedArgs[i] = ScrubPIIValue(arg)
	}
	Info(ctx, ScrubPII(msg), scrubbedArgs...)
}

// SafeError logs an error message with PII scrubbing applied.
func SafeError(ctx context.Context, msg string, args ...any) {
	scrubbedArgs := make([]any, len(args))
	for i, arg := range args {
		scrubbedArgs[i] = ScrubPIIValue(arg)
	}
	Error(ctx, ScrubPII(msg), scrubbedArgs...)
}

// SafeDebug logs a debug message with PII scrubbing applied.
func SafeDebug(ctx context.Context, msg string, args ...any) {
	scrubbedArgs := make([]any, len(args))
	for i, arg := range args {
		scrubbedArgs[i] = ScrubPIIValue(arg)
	}
	Debug(ctx, ScrubPII(msg), scrubbedArgs...)
}

// SafeWarn logs a warning message with PII scrubbing applied.
func SafeWarn(ctx context.Context, msg string, args ...any) {
	scrubbedArgs := make([]any, len(args))
	for i, arg := range args {
		scrubbedArgs[i] = ScrubPIIValue(arg)
	}
	Warn(ctx, ScrubPII(msg), scrubbedArgs...)
}
