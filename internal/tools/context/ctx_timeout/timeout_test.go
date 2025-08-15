package ctx_timeout_test

import (
	"context"
	"testing"
	"time"

	timeoutCtx "github.com/DACA-Project/daca-api/internal/tools/context/ctx_timeout"
)

func TestWithDatabaseTimeout(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctxWithTimeout, cancel := timeoutCtx.WithDatabaseTimeout(ctx)
	defer cancel()

	// Verify timeout is set correctly
	deadline, ok := ctxWithTimeout.Deadline()
	if !ok {
		t.Fatal("Expected context to have deadline")
	}

	expectedDeadline := time.Now().Add(timeoutCtx.DefaultDatabaseTimeout)
	timeDiff := deadline.Sub(expectedDeadline)
	if timeDiff > time.Second || timeDiff < -time.Second {
		t.Fatalf("Expected deadline within 1 second of %v, got %v", expectedDeadline, deadline)
	}

	// Test that context cancellation works
	select {
	case <-ctxWithTimeout.Done():
		t.Fatal("Context should not be done yet")
	default:
		// This is expected
	}
}

func TestWithS3Timeout(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctxWithTimeout, cancel := timeoutCtx.WithS3Timeout(ctx)
	defer cancel()

	deadline, ok := ctxWithTimeout.Deadline()
	if !ok {
		t.Fatal("Expected context to have deadline")
	}

	expectedDeadline := time.Now().Add(timeoutCtx.DefaultS3Timeout)
	timeDiff := deadline.Sub(expectedDeadline)
	if timeDiff > time.Second || timeDiff < -time.Second {
		t.Fatalf("Expected deadline within 1 second of %v, got %v", expectedDeadline, deadline)
	}
}

func TestWithVaultTimeout(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctxWithTimeout, cancel := timeoutCtx.WithVaultTimeout(ctx)
	defer cancel()

	deadline, ok := ctxWithTimeout.Deadline()
	if !ok {
		t.Fatal("Expected context to have deadline")
	}

	expectedDeadline := time.Now().Add(timeoutCtx.DefaultVaultTimeout)
	timeDiff := deadline.Sub(expectedDeadline)
	if timeDiff > time.Second || timeDiff < -time.Second {
		t.Fatalf("Expected deadline within 1 second of %v, got %v", expectedDeadline, deadline)
	}
}

func TestWithTelegramTimeout(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctxWithTimeout, cancel := timeoutCtx.WithTelegramTimeout(ctx)
	defer cancel()

	deadline, ok := ctxWithTimeout.Deadline()
	if !ok {
		t.Fatal("Expected context to have deadline")
	}

	expectedDeadline := time.Now().Add(timeoutCtx.DefaultTelegramTimeout)
	timeDiff := deadline.Sub(expectedDeadline)
	if timeDiff > time.Second || timeDiff < -time.Second {
		t.Fatalf("Expected deadline within 1 second of %v, got %v", expectedDeadline, deadline)
	}
}

func TestTimeoutCancellation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctxWithTimeout, cancel := timeoutCtx.WithCustomTimeout(ctx, 10*time.Millisecond)
	defer cancel()

	// Wait for timeout to occur
	select {
	case <-ctxWithTimeout.Done():
		if ctxWithTimeout.Err() != context.DeadlineExceeded {
			t.Fatalf("Expected DeadlineExceeded, got %v", ctxWithTimeout.Err())
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Context should have timed out")
	}
}

func TestManualCancellation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ctxWithTimeout, cancel := timeoutCtx.WithDatabaseTimeout(ctx)

	// Cancel immediately
	cancel()

	select {
	case <-ctxWithTimeout.Done():
		if ctxWithTimeout.Err() != context.Canceled {
			t.Fatalf("Expected Canceled, got %v", ctxWithTimeout.Err())
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Context should have been canceled")
	}
}

func TestNestedTimeouts(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	// Create a shorter timeout context first
	shortCtx, shortCancel := timeoutCtx.WithCustomTimeout(ctx, 50*time.Millisecond)
	defer shortCancel()

	// Create a longer timeout context from the short one
	longCtx, longCancel := timeoutCtx.WithCustomTimeout(shortCtx, 200*time.Millisecond)
	defer longCancel()

	// The shorter timeout should win
	select {
	case <-longCtx.Done():
		if longCtx.Err() != context.DeadlineExceeded {
			t.Fatalf("Expected DeadlineExceeded, got %v", longCtx.Err())
		}
	case <-time.After(150 * time.Millisecond):
		t.Fatal("Context should have timed out from the shorter deadline")
	}
}

func TestExecuteWithTimeout(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	// Test successful execution
	err := timeoutCtx.ExecuteWithDatabaseTimeout(ctx, func(_ context.Context) error {
		// Quick operation that should succeed
		time.Sleep(1 * time.Millisecond)
		return nil
	})
	if err != nil {
		t.Fatalf("Expected successful execution, got error: %v", err)
	}

	// Test timeout
	err = timeoutCtx.WithTimeoutExecute(
		ctx,
		10*time.Millisecond,
		func(ctxWithTimeout context.Context) error {
			// Long operation that should timeout
			select {
			case <-time.After(50 * time.Millisecond):
				return nil
			case <-ctxWithTimeout.Done():
				return ctxWithTimeout.Err()
			}
		},
	)
	if err == nil {
		t.Fatal("Expected timeout error, got nil")
	}
}

func TestExecuteWithTimeoutResult(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	// Test successful execution with result
	result, err := timeoutCtx.ExecuteWithS3TimeoutResult(
		ctx,
		func(_ context.Context) (string, error) {
			// Quick operation that should succeed
			time.Sleep(1 * time.Millisecond)
			return "success", nil
		},
	)
	if err != nil {
		t.Fatalf("Expected successful execution, got error: %v", err)
	}
	if result != "success" {
		t.Fatalf("Expected 'success', got '%s'", result)
	}

	// Test timeout with result
	_, err = timeoutCtx.WithTimeoutExecuteResult(
		ctx,
		10*time.Millisecond,
		func(ctxWithTimeout context.Context) (string, error) {
			// Long operation that should timeout
			select {
			case <-time.After(50 * time.Millisecond):
				return "should not return", nil
			case <-ctxWithTimeout.Done():
				return "", ctxWithTimeout.Err()
			}
		},
	)
	if err == nil {
		t.Fatal("Expected timeout error, got nil")
	}
}

func TestExecuteWithSpecificServiceTimeouts(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	tests := []struct {
		name     string
		execFunc func(context.Context, timeoutCtx.ExecuteFunc) error
		timeout  time.Duration
	}{
		{"Database", timeoutCtx.ExecuteWithDatabaseTimeout, timeoutCtx.DefaultDatabaseTimeout},
		{"S3", timeoutCtx.ExecuteWithS3Timeout, timeoutCtx.DefaultS3Timeout},
		{"Vault", timeoutCtx.ExecuteWithVaultTimeout, timeoutCtx.DefaultVaultTimeout},
		{"Telegram", timeoutCtx.ExecuteWithTelegramTimeout, timeoutCtx.DefaultTelegramTimeout},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			start := time.Now()
			err := tt.execFunc(ctx, func(ctxWithTimeout context.Context) error {
				// Check that context has correct deadline
				deadline, ok := ctxWithTimeout.Deadline()
				if !ok {
					t.Fatal("Expected context to have deadline")
				}

				// Verify the timeout is approximately correct (within 1 second)
				expectedDeadline := start.Add(tt.timeout)
				timeDiff := deadline.Sub(expectedDeadline)
				if timeDiff > time.Second || timeDiff < -time.Second {
					t.Fatalf(
						"Expected deadline within 1 second of %v, got %v",
						expectedDeadline,
						deadline,
					)
				}

				return nil
			})
			if err != nil {
				t.Fatalf("Expected successful execution for %s, got error: %v", tt.name, err)
			}
		})
	}
}
