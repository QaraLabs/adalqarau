package error_notification

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

// ErrorLimiter provides rate limiting and deduplication for error notifications.
type ErrorLimiter struct {
	// Configuration
	rateLimitWindow     time.Duration
	maxErrorsPerWindow  int
	deduplicationWindow time.Duration
	maxErrorBodySize    int

	// Components
	redactor *DataRedactor

	// State
	mu             sync.RWMutex
	rateLimitState *rateLimitState
	errorHashes    map[string]time.Time // hash -> first occurrence time
}

type rateLimitState struct {
	windowStart time.Time
	errorCount  int
}

// NewErrorLimiter creates a new ErrorLimiter with the given configuration.
func NewErrorLimiter(
	rateLimitWindow time.Duration,
	maxErrorsPerWindow int,
	deduplicationWindow time.Duration,
	maxErrorBodySize int,
) *ErrorLimiter {
	return &ErrorLimiter{
		rateLimitWindow:     rateLimitWindow,
		maxErrorsPerWindow:  maxErrorsPerWindow,
		deduplicationWindow: deduplicationWindow,
		maxErrorBodySize:    maxErrorBodySize,
		redactor:            NewDataRedactor(),
		rateLimitState: &rateLimitState{
			windowStart: time.Now(),
			errorCount:  0,
		},
		errorHashes: make(map[string]time.Time),
	}
}

// ShouldSendNotification checks if the error notification should be sent.
// It returns true if the notification should be sent, false if it should be suppressed.
// It also returns the potentially redacted error message.
func (l *ErrorLimiter) ShouldSendNotification(errorMessage string) (bool, string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	// Redact the error message first
	redactedMessage := l.redactSensitiveData(errorMessage)

	// Generate hash for deduplication based on the redacted message
	errorHash := l.generateErrorHash(redactedMessage)

	// Clean up expired entries
	l.cleanupExpiredEntries(now)

	// Check for duplicate within deduplication window
	if lastSeen, exists := l.errorHashes[errorHash]; exists {
		if now.Sub(lastSeen) < l.deduplicationWindow {
			return false, redactedMessage // Suppress duplicate
		}
	}

	// Check rate limit
	if l.isRateLimited(now) {
		return false, redactedMessage // Suppress due to rate limit
	}

	// Update state
	l.errorHashes[errorHash] = now
	l.rateLimitState.errorCount++

	return true, redactedMessage
}

// isRateLimited checks if we've exceeded the rate limit.
func (l *ErrorLimiter) isRateLimited(now time.Time) bool {
	// Check if we need to reset the window
	if now.Sub(l.rateLimitState.windowStart) >= l.rateLimitWindow {
		l.rateLimitState.windowStart = now
		l.rateLimitState.errorCount = 0
	}

	return l.rateLimitState.errorCount >= l.maxErrorsPerWindow
}

// cleanupExpiredEntries removes expired entries from the deduplication map.
func (l *ErrorLimiter) cleanupExpiredEntries(now time.Time) {
	for hash, timestamp := range l.errorHashes {
		if now.Sub(timestamp) > l.deduplicationWindow {
			delete(l.errorHashes, hash)
		}
	}
}

// generateErrorHash creates a SHA256 hash of the error message for deduplication.
func (l *ErrorLimiter) generateErrorHash(message string) string {
	hash := sha256.Sum256([]byte(message))
	return hex.EncodeToString(hash[:])
}

// redactSensitiveData removes potentially sensitive information from error messages.
func (l *ErrorLimiter) redactSensitiveData(message string) string {
	return l.redactor.RedactAndLimitSize(message, l.maxErrorBodySize)
}

// GetStats returns current statistics about the limiter.
func (l *ErrorLimiter) GetStats() LimiterStats {
	l.mu.RLock()
	defer l.mu.RUnlock()

	now := time.Now()
	return LimiterStats{
		CurrentWindowStart:      l.rateLimitState.windowStart,
		CurrentWindowErrorCount: l.rateLimitState.errorCount,
		DeduplicationEntries:    len(l.errorHashes),
		TimeUntilWindowReset:    l.rateLimitWindow - now.Sub(l.rateLimitState.windowStart),
	}
}

// LimiterStats provides information about the current state of the limiter.
type LimiterStats struct {
	CurrentWindowStart      time.Time
	CurrentWindowErrorCount int
	DeduplicationEntries    int
	TimeUntilWindowReset    time.Duration
}
