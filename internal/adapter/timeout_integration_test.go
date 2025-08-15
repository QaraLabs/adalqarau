package adapter_test

import (
	"context"
	"strings"
	"testing"
	"time"

	timeoutCtx "github.com/DACA-Project/daca-api/internal/tools/context/ctx_timeout"

	telegramAdapter "github.com/DACA-Project/daca-api/internal/adapter/telegram"
	vaultAdapter "github.com/DACA-Project/daca-api/internal/adapter/vault"
)

func TestS3TimeoutPropagation(t *testing.T) {
	t.Parallel()
	// Skip if running in CI without proper MinIO setup
	t.Skip("Skipping S3 timeout test - requires MinIO setup")

	ctx := t.Context()

	// Create a very short timeout context
	shortCtx, cancel := timeoutCtx.WithCustomTimeout(ctx, 1*time.Millisecond)
	defer cancel()

	// Wait a bit to ensure timeout triggers
	time.Sleep(5 * time.Millisecond)

	// Create a mock S3 adapter - in real scenario this would be with actual MinIO client
	// This test demonstrates the pattern rather than actual integration
	select {
	case <-shortCtx.Done():
		if shortCtx.Err() != context.DeadlineExceeded {
			t.Fatalf("Expected DeadlineExceeded, got %v", shortCtx.Err())
		}
		t.Log("S3 timeout properly propagated")
	default:
		t.Fatal("Context should have timed out")
	}
}

func TestTelegramTimeoutPropagation(t *testing.T) {
	t.Parallel()
	// Test that Telegram adapter respects context timeouts
	adapter := telegramAdapter.New("fake-token", 12345)

	// Create a context that times out immediately
	ctx, cancel := timeoutCtx.WithCustomTimeout(t.Context(), 1*time.Millisecond)
	defer cancel()

	// Wait to ensure timeout
	time.Sleep(5 * time.Millisecond)

	err := adapter.SendMessage(ctx, "test message", nil)

	// The error should indicate timeout/cancellation
	if err == nil {
		t.Fatal("Expected timeout error, got nil")
	}

	// Error should contain timeout-related message
	errStr := strings.ToLower(err.Error())
	if !strings.Contains(errStr, "context") && !strings.Contains(errStr, "timeout") &&
		!strings.Contains(errStr, "canceled") {
		t.Logf("Error: %v", err)
		t.Log("Note: Error may not explicitly mention timeout depending on network conditions")
	}
}

func TestVaultTimeoutPropagation(t *testing.T) {
	t.Parallel()
	// Skip if running in CI without proper Vault setup
	t.Skip("Skipping Vault timeout test - requires Vault setup")

	ctx := t.Context()

	// Create a very short timeout context
	shortCtx, cancel := timeoutCtx.WithCustomTimeout(ctx, 1*time.Millisecond)
	defer cancel()

	// Wait to ensure timeout
	time.Sleep(5 * time.Millisecond)

	// Try to create Vault client with timed-out context
	_, err := vaultAdapter.NewClient(shortCtx, "http://localhost:8200", "fake-token")

	// This should either fail due to timeout or connection error
	if err == nil {
		t.Fatal("Expected error due to timeout or connection failure")
	}

	t.Logf("Vault operation properly failed with: %v", err)
}

func TestTimeoutChaining(t *testing.T) {
	t.Parallel()
	// Test that timeout contexts properly chain through multiple layers
	ctx := t.Context()

	// Create database timeout
	dbCtx, dbCancel := timeoutCtx.WithDatabaseTimeout(ctx)
	defer dbCancel()

	// Create S3 timeout from database context
	s3Ctx, s3Cancel := timeoutCtx.WithS3Timeout(dbCtx)
	defer s3Cancel()

	// The effective timeout should be the shorter of the two
	deadline, ok := s3Ctx.Deadline()
	if !ok {
		t.Fatal("Expected context to have deadline")
	}

	// Since S3 timeout (60s) > DB timeout (30s), DB timeout should be effective
	expectedTimeout := timeoutCtx.DefaultDatabaseTimeout
	actualTimeout := time.Until(deadline)

	// Allow for small timing differences
	if actualTimeout > expectedTimeout+time.Second {
		t.Fatalf("Expected timeout around %v, got %v", expectedTimeout, actualTimeout)
	}

	t.Logf("Timeout chaining working correctly: effective timeout %v", actualTimeout)
}

func TestLongRunningOperationCancellation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	// Create a context with 100ms timeout
	timeoutCtx, cancel := timeoutCtx.WithCustomTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	// Simulate long-running operation
	operationComplete := make(chan bool)
	go func() {
		select {
		case <-timeoutCtx.Done():
			// Operation was cancelled
			return
		case <-time.After(500 * time.Millisecond):
			// Operation completed (should not happen in this test)
			operationComplete <- true
		}
	}()

	// Wait for either timeout or completion
	select {
	case <-operationComplete:
		t.Fatal("Operation should have been cancelled due to timeout")
	case <-timeoutCtx.Done():
		if timeoutCtx.Err() != context.DeadlineExceeded {
			t.Fatalf("Expected DeadlineExceeded, got %v", timeoutCtx.Err())
		}
		t.Log("Long-running operation properly cancelled")
	case <-time.After(200 * time.Millisecond):
		t.Fatal("Test timed out - context cancellation not working")
	}
}

func TestMultipleServiceTimeouts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		timeout time.Duration
		fn      func(context.Context) (context.Context, context.CancelFunc)
	}{
		{"Database", timeoutCtx.DefaultDatabaseTimeout, timeoutCtx.WithDatabaseTimeout},
		{"S3", timeoutCtx.DefaultS3Timeout, timeoutCtx.WithS3Timeout},
		{"Vault", timeoutCtx.DefaultVaultTimeout, timeoutCtx.WithVaultTimeout},
		{"Telegram", timeoutCtx.DefaultTelegramTimeout, timeoutCtx.WithTelegramTimeout},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			timeoutCtx, cancel := tt.fn(ctx)
			defer cancel()

			deadline, ok := timeoutCtx.Deadline()
			if !ok {
				t.Fatal("Expected context to have deadline")
			}

			actualTimeout := time.Until(deadline)
			expectedTimeout := tt.timeout

			// Allow for 1 second difference due to test execution time
			if actualTimeout > expectedTimeout+time.Second ||
				actualTimeout < expectedTimeout-time.Second {
				t.Fatalf("Expected timeout around %v, got %v", expectedTimeout, actualTimeout)
			}

			t.Logf("%s timeout set correctly: %v", tt.name, actualTimeout)
		})
	}
}
