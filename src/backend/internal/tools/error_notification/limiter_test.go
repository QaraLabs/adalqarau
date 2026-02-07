package error_notification //nolint:testpackage // white-box testing requires access to internal fields

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewErrorLimiter(t *testing.T) {
	rateLimitWindow := 1 * time.Minute
	maxErrorsPerWindow := 5
	deduplicationWindow := 10 * time.Second
	maxErrorBodySize := 1000

	limiter := NewErrorLimiter(
		rateLimitWindow,
		maxErrorsPerWindow,
		deduplicationWindow,
		maxErrorBodySize,
	)

	assert.NotNil(t, limiter)
}

func TestErrorLimiter_ShouldSendNotification_FirstError(t *testing.T) {
	limiter := NewErrorLimiter(
		1*time.Minute,
		5,
		10*time.Second,
		1000,
	)

	errorMessage := "test error message"
	shouldSend, processedMsg := limiter.ShouldSendNotification(errorMessage)

	assert.True(t, shouldSend)
	assert.Equal(t, errorMessage, processedMsg)
	assert.Len(t, limiter.entries, 1)
}

func TestErrorLimiter_ShouldSendNotification_Deduplication(t *testing.T) {
	limiter := NewErrorLimiter(
		1*time.Minute,
		5,
		10*time.Second,
		1000,
	)

	errorMessage := "duplicate error"

	// First occurrence should be sent
	shouldSend, processedMsg := limiter.ShouldSendNotification(errorMessage)
	assert.True(t, shouldSend)
	assert.Equal(t, errorMessage, processedMsg)

	// Second occurrence within deduplication window should NOT be sent
	shouldSend, processedMsg = limiter.ShouldSendNotification(errorMessage)
	assert.False(t, shouldSend)
	assert.Equal(t, errorMessage, processedMsg)
}

func TestErrorLimiter_ShouldSendNotification_DifferentErrors(t *testing.T) {
	limiter := NewErrorLimiter(
		1*time.Minute,
		5,
		10*time.Second,
		1000,
	)

	error1 := "first error"
	error2 := "second error"

	shouldSend1, _ := limiter.ShouldSendNotification(error1)
	assert.True(t, shouldSend1)

	shouldSend2, _ := limiter.ShouldSendNotification(error2)
	assert.True(t, shouldSend2)

	assert.Len(t, limiter.entries, 2)
}

func TestErrorLimiter_ShouldSendNotification_RateLimit(t *testing.T) {
	limiter := NewErrorLimiter(
		1*time.Minute,
		3, // Max 3 errors per window
		10*time.Second,
		1000,
	)

	// Send 3 different errors (all should be sent)
	for i := range 3 {
		errorMessage := "error " + string(rune('A'+i))
		shouldSend, _ := limiter.ShouldSendNotification(errorMessage)
		assert.True(t, shouldSend, "Error %d should be sent", i+1)
	}

	// Fourth error should be rate limited
	shouldSend, _ := limiter.ShouldSendNotification("error D")
	assert.False(t, shouldSend, "Fourth error should be rate limited")
}

func TestErrorLimiter_ShouldSendNotification_MessageTruncation(t *testing.T) {
	maxSize := 50
	limiter := NewErrorLimiter(
		1*time.Minute,
		5,
		10*time.Second,
		maxSize,
	)

	longMessage := strings.Repeat("a", 100)
	shouldSend, processedMsg := limiter.ShouldSendNotification(longMessage)

	assert.True(t, shouldSend)
	assert.Len(t, processedMsg, maxSize+len("... [TRUNCATED]"))
	assert.True(t, strings.HasSuffix(processedMsg, "... [TRUNCATED]"))
	assert.Equal(t, longMessage[:maxSize]+"... [TRUNCATED]", processedMsg)
}

func TestErrorLimiter_ShouldSendNotification_NoTruncationForShortMessages(t *testing.T) {
	limiter := NewErrorLimiter(
		1*time.Minute,
		5,
		10*time.Second,
		1000,
	)

	shortMessage := "short error"
	shouldSend, processedMsg := limiter.ShouldSendNotification(shortMessage)

	assert.True(t, shouldSend)
	assert.Equal(t, shortMessage, processedMsg)
	assert.False(t, strings.HasSuffix(processedMsg, "... [TRUNCATED]"))
}

func TestErrorLimiter_CleanOldEntries(t *testing.T) {
	limiter := NewErrorLimiter(
		100*time.Millisecond, // Very short window for testing
		5,
		10*time.Second,
		1000,
	)

	// Add first error
	shouldSend1, _ := limiter.ShouldSendNotification("error 1")
	assert.True(t, shouldSend1)
	assert.Len(t, limiter.entries, 1)

	// Wait for window to expire
	time.Sleep(150 * time.Millisecond)

	// Add second error - should clean up old entry
	shouldSend2, _ := limiter.ShouldSendNotification("error 2")
	assert.True(t, shouldSend2)
	assert.Len(t, limiter.entries, 1, "Old entry should be cleaned up")
}

func TestErrorLimiter_DeduplicationWindowExpiry(t *testing.T) {
	limiter := NewErrorLimiter(
		1*time.Minute,
		5,
		100*time.Millisecond, // Very short deduplication window
		1000,
	)

	errorMessage := "duplicate error"

	// First occurrence
	shouldSend1, _ := limiter.ShouldSendNotification(errorMessage)
	assert.True(t, shouldSend1)

	// Immediate duplicate - should be blocked
	shouldSend2, _ := limiter.ShouldSendNotification(errorMessage)
	assert.False(t, shouldSend2)

	// Wait for deduplication window to expire
	time.Sleep(150 * time.Millisecond)

	// Same error after window expiry - should be sent again
	shouldSend3, _ := limiter.ShouldSendNotification(errorMessage)
	assert.True(t, shouldSend3)
}

func TestErrorLimiter_ConcurrentAccess(t *testing.T) {
	limiter := NewErrorLimiter(
		1*time.Minute,
		100,
		10*time.Second,
		1000,
	)

	// Run concurrent notifications
	done := make(chan bool)
	for i := range 10 {
		go func(_ int) {
			for range 5 {
				errorMessage := "concurrent error"
				limiter.ShouldSendNotification(errorMessage)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for range 10 {
		<-done
	}

	// Just verify it didn't crash - the exact count may vary due to concurrency
	assert.NotNil(t, limiter.entries)
}

func TestErrorLimiter_HashCreation(t *testing.T) {
	limiter := NewErrorLimiter(
		1*time.Minute,
		5,
		10*time.Second,
		1000,
	)

	// Same message should produce same hash
	hash1 := limiter.createHash("test message")
	hash2 := limiter.createHash("test message")
	assert.Equal(t, hash1, hash2)

	// Different messages should produce different hashes
	hash3 := limiter.createHash("different message")
	assert.NotEqual(t, hash1, hash3)

	// Hash should be a valid hex string
	assert.Regexp(t, "^[a-f0-9]{32}$", hash1)
}

func TestErrorLimiter_TruncateMessage_ExactSize(t *testing.T) {
	maxSize := 50
	limiter := NewErrorLimiter(
		1*time.Minute,
		5,
		10*time.Second,
		maxSize,
	)

	// Message exactly at max size - should not be truncated
	message := strings.Repeat("a", maxSize)
	truncated := limiter.truncateMessage(message)
	assert.Equal(t, message, truncated)
	assert.False(t, strings.HasSuffix(truncated, "... [TRUNCATED]"))
}

func TestErrorLimiter_MultipleUniqueErrors(t *testing.T) {
	limiter := NewErrorLimiter(
		1*time.Minute,
		10,
		10*time.Second,
		1000,
	)

	// Add multiple unique errors
	for i := range 5 {
		errorMessage := "error " + string(rune('A'+i))
		shouldSend, _ := limiter.ShouldSendNotification(errorMessage)
		assert.True(t, shouldSend, "Error %d should be sent", i+1)
	}

	assert.Len(t, limiter.entries, 5)

	// Try to send duplicates - all should be blocked
	for i := range 5 {
		errorMessage := "error " + string(rune('A'+i))
		shouldSend, _ := limiter.ShouldSendNotification(errorMessage)
		assert.False(t, shouldSend, "Duplicate error %d should be blocked", i+1)
	}

	// Entry count should remain the same
	assert.Len(t, limiter.entries, 5)
}

func TestErrorLimiter_RateLimitRecovery(t *testing.T) {
	limiter := NewErrorLimiter(
		100*time.Millisecond, // Very short window
		2,                    // Max 2 errors
		10*time.Second,
		1000,
	)

	// Send 2 errors (should both be sent)
	shouldSend1, _ := limiter.ShouldSendNotification("error 1")
	shouldSend2, _ := limiter.ShouldSendNotification("error 2")
	assert.True(t, shouldSend1)
	assert.True(t, shouldSend2)

	// Third should be rate limited
	shouldSend3, _ := limiter.ShouldSendNotification("error 3")
	assert.False(t, shouldSend3)

	// Wait for rate limit window to expire
	time.Sleep(150 * time.Millisecond)

	// Should be able to send again
	shouldSend4, _ := limiter.ShouldSendNotification("error 4")
	assert.True(t, shouldSend4)
}
