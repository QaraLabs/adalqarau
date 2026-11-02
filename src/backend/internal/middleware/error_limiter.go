package middleware

import (
	"crypto/md5"
	"encoding/hex"
	"sync"
	"time"
)

// errorEntry represents a single error record with timestamp and hash for deduplication.
type errorEntry struct {
	Timestamp time.Time
	Hash      string
}

// errorLimiter manages rate limiting and deduplication of error notifications.
type errorLimiter struct {
	mu                  sync.RWMutex
	entries             []errorEntry
	rateLimitWindow     time.Duration
	maxErrorsPerWindow  int
	deduplicationWindow time.Duration
	maxErrorBodySize    int
}

// newErrorLimiter creates a new errorLimiter with the specified configuration.
func newErrorLimiter(
	rateLimitWindow time.Duration,
	maxErrorsPerWindow int,
	deduplicationWindow time.Duration,
	maxErrorBodySize int,
) *errorLimiter {
	return &errorLimiter{
		rateLimitWindow:     rateLimitWindow,
		maxErrorsPerWindow:  maxErrorsPerWindow,
		deduplicationWindow: deduplicationWindow,
		maxErrorBodySize:    maxErrorBodySize,
	}
}

// ShouldSendNotification checks if the error notification should be sent
// based on rate limiting and deduplication rules.
// Returns (shouldSend, processedMessage).
func (l *errorLimiter) ShouldSendNotification(errorMessage string) (bool, string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	// Clean up old entries
	l.cleanOldEntries(now)

	// Create hash for deduplication
	hash := l.createHash(errorMessage)

	// Check for recent duplicates
	if l.isDuplicate(hash, now) {
		return false, errorMessage
	}

	// Check rate limit
	if l.isRateLimited(now) {
		return false, errorMessage
	}

	// Truncate message if too long
	processedMessage := l.truncateMessage(errorMessage)

	// Add new entry
	l.entries = append(l.entries, errorEntry{
		Timestamp: now,
		Hash:      hash,
	})

	return true, processedMessage
}

// cleanOldEntries removes entries older than the rate limit window.
func (l *errorLimiter) cleanOldEntries(now time.Time) {
	cutoff := now.Add(-l.rateLimitWindow)
	validEntries := make([]errorEntry, 0, len(l.entries))

	for _, entry := range l.entries {
		if entry.Timestamp.After(cutoff) {
			validEntries = append(validEntries, entry)
		}
	}

	l.entries = validEntries
}

// isDuplicate checks if we've seen this error recently.
func (l *errorLimiter) isDuplicate(hash string, now time.Time) bool {
	cutoff := now.Add(-l.deduplicationWindow)

	for _, entry := range l.entries {
		if entry.Hash == hash && entry.Timestamp.After(cutoff) {
			return true
		}
	}

	return false
}

// isRateLimited checks if we've exceeded the rate limit.
func (l *errorLimiter) isRateLimited(now time.Time) bool {
	cutoff := now.Add(-l.rateLimitWindow)
	count := 0

	for _, entry := range l.entries {
		if entry.Timestamp.After(cutoff) {
			count++
		}
	}

	return count >= l.maxErrorsPerWindow
}

// createHash creates an MD5 hash of the error message for deduplication.
func (l *errorLimiter) createHash(message string) string {
	hasher := md5.New()
	hasher.Write([]byte(message))
	return hex.EncodeToString(hasher.Sum(nil))
}

// truncateMessage truncates the error message if it exceeds the maximum size.
func (l *errorLimiter) truncateMessage(message string) string {
	if len(message) <= l.maxErrorBodySize {
		return message
	}

	return message[:l.maxErrorBodySize] + "... [TRUNCATED]"
}
