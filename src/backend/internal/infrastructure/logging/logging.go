// Package logging builds the process logger and the attributes that keep log
// lines free of personal data. Bootstrap calls New once per process and passes
// the logger down through constructors.
package logging

import (
	"io"
	"log/slog"
	"os"
	"regexp"
)

// New returns the process logger on stderr: text at debug level for local
// development, JSON at info level everywhere else.
func New(isLocal bool) *slog.Logger {
	return newLogger(os.Stderr, isLocal)
}

func newLogger(output io.Writer, isLocal bool) *slog.Logger {
	var handler slog.Handler
	if isLocal {
		handler = slog.NewTextHandler(output, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		handler = slog.NewJSONHandler(output, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	return slog.New(handler)
}

// Required returns logger, or panics if it is nil. Constructors use it so a
// missing logger stops the process at startup instead of panicking on the first
// line logged by some rare failure path.
func Required(logger *slog.Logger) *slog.Logger {
	if logger == nil {
		panic("logging: nil logger")
	}
	return logger
}

// WithError adds error to structured logging arguments.
func WithError(err error) slog.Attr {
	return slog.Any("error", err)
}

// PII Scrubbing patterns - improved and compiled once for performance.
var (
	_emailPattern = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	_tokenPattern = regexp.MustCompile(
		`(?i)(token|key|secret|password|auth)["\s]*[:=]["\s]*[a-zA-Z0-9+/=]{8,}`,
	)
	_binPattern   = regexp.MustCompile(`\b\d{12}\b`) // 12-digit BIN numbers
	_phonePattern = regexp.MustCompile(`\+?\d{1,4}[-.\s]?\(?\d{1,4}\)?[-.\s]?\d{1,4}[-.\s]?\d{1,9}`)
	_cardPattern  = regexp.MustCompile(`\b\d{4}[-\s]?\d{4}[-\s]?\d{4}[-\s]?\d{4}\b`)
	_jwtPattern   = regexp.MustCompile(`\b[A-Za-z0-9\-_=]+\.[A-Za-z0-9\-_=]+\.[A-Za-z0-9\-_=]+\b`)
)

// ScrubPII removes personally identifiable information from a string for safe logging.
// This includes emails, tokens, BINs, phone numbers, credit card numbers, and JWTs.
func ScrubPII(input string) string {
	result := input

	// Replace emails
	result = _emailPattern.ReplaceAllString(result, "[EMAIL_REDACTED]")

	// Replace JWT tokens first (more specific)
	result = _jwtPattern.ReplaceAllString(result, "[JWT_REDACTED]")

	// Replace other tokens/secrets
	result = _tokenPattern.ReplaceAllString(result, "$1: [TOKEN_REDACTED]")

	// Replace credit card numbers
	result = _cardPattern.ReplaceAllString(result, "[CARD_REDACTED]")

	// Replace BIN numbers
	result = _binPattern.ReplaceAllString(result, "[BIN_REDACTED]")

	// Replace phone numbers
	result = _phonePattern.ReplaceAllString(result, "[PHONE_REDACTED]")

	return result
}

// WithSafeString adds a string field after scrubbing PII.
func WithSafeString(key, value string) slog.Attr {
	return slog.String(key, ScrubPII(value))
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
