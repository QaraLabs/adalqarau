package retry //nolint:testpackage // white-box testing requires access to internal fields

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	assert.Equal(t, uint(DefaultMaxRetries), cfg.MaxRetries)
	assert.Equal(t, DefaultBaseDelayMs*time.Millisecond, cfg.BaseDelay)
	assert.Equal(t, DefaultMaxDelaySeconds*time.Second, cfg.MaxDelay)
	assert.InEpsilon(t, DefaultBackoffFactor, cfg.BackoffFactor, 0.0001)
	assert.Nil(t, cfg.OnRetry)
}

func TestNew(t *testing.T) {
	cfg := Config{
		MaxRetries:    5,
		BaseDelay:     200 * time.Millisecond,
		MaxDelay:      10 * time.Second,
		BackoffFactor: 3.0,
	}

	retrier := New(cfg)

	assert.NotNil(t, retrier)
	assert.Equal(t, cfg, retrier.config)
}

func TestRetrier_Do_Success(t *testing.T) {
	cfg := DefaultConfig()
	retrier := New(cfg)
	ctx := t.Context()

	callCount := 0
	operation := func(_ context.Context) error {
		callCount++
		return nil
	}

	err := retrier.Do(ctx, operation)

	require.NoError(t, err)
	assert.Equal(t, 1, callCount)
}

func TestRetrier_Do_SuccessAfterRetries(t *testing.T) {
	cfg := DefaultConfig()
	retrier := New(cfg)
	ctx := t.Context()

	callCount := 0
	operation := func(_ context.Context) error {
		callCount++
		if callCount < 3 {
			return errors.New("temporary error")
		}
		return nil
	}

	err := retrier.Do(ctx, operation)

	require.NoError(t, err)
	assert.Equal(t, 3, callCount)
}

func TestRetrier_Do_AllRetriesFail(t *testing.T) {
	cfg := Config{
		MaxRetries:    3,
		BaseDelay:     10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		BackoffFactor: 2.0,
	}
	retrier := New(cfg)
	ctx := t.Context()

	callCount := 0
	expectedErr := errors.New("persistent error")
	operation := func(_ context.Context) error {
		callCount++
		return expectedErr
	}

	err := retrier.Do(ctx, operation)

	require.Error(t, err)
	assert.Equal(t, int(cfg.MaxRetries), callCount)
}

func TestRetrier_Do_ContextCancellation(t *testing.T) {
	cfg := DefaultConfig()
	retrier := New(cfg)
	ctx, cancel := context.WithCancel(t.Context())
	cancel() // Cancel immediately

	operation := func(_ context.Context) error {
		return errors.New("should not succeed")
	}

	err := retrier.Do(ctx, operation)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "context canceled")
}

func TestRetrier_Do_WithOnRetryCallback(t *testing.T) {
	retryCallbacks := []uint{}
	retryErrors := []error{}

	cfg := Config{
		MaxRetries:    3,
		BaseDelay:     10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		BackoffFactor: 2.0,
		OnRetry: func(n uint, err error) {
			retryCallbacks = append(retryCallbacks, n)
			retryErrors = append(retryErrors, err)
		},
	}
	retrier := New(cfg)
	ctx := t.Context()

	callCount := 0
	expectedErr := errors.New("test error")
	operation := func(_ context.Context) error {
		callCount++
		if callCount < 3 {
			return expectedErr
		}
		return nil
	}

	err := retrier.Do(ctx, operation)

	require.NoError(t, err)
	assert.Equal(t, 3, callCount)
	assert.Len(t, retryCallbacks, 2) // Two retries before success
	assert.Equal(t, uint(0), retryCallbacks[0])
	assert.Equal(t, uint(1), retryCallbacks[1])
	assert.Equal(t, expectedErr, retryErrors[0])
	assert.Equal(t, expectedErr, retryErrors[1])
}

func TestRetrier_DoWithResult_Success(t *testing.T) {
	cfg := DefaultConfig()
	retrier := New(cfg)
	ctx := t.Context()

	expectedResult := "success"
	callCount := 0
	operation := func(_ context.Context) (interface{}, error) {
		callCount++
		return expectedResult, nil
	}

	result, err := retrier.DoWithResult(ctx, operation)

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	assert.Equal(t, 1, callCount)
}

func TestRetrier_DoWithResult_SuccessAfterRetries(t *testing.T) {
	cfg := DefaultConfig()
	retrier := New(cfg)
	ctx := t.Context()

	expectedResult := 42
	callCount := 0
	operation := func(_ context.Context) (interface{}, error) {
		callCount++
		if callCount < 3 {
			return nil, errors.New("temporary error")
		}
		return expectedResult, nil
	}

	result, err := retrier.DoWithResult(ctx, operation)

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	assert.Equal(t, 3, callCount)
}

func TestRetrier_DoWithResult_AllRetriesFail(t *testing.T) {
	cfg := Config{
		MaxRetries:    3,
		BaseDelay:     10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		BackoffFactor: 2.0,
	}
	retrier := New(cfg)
	ctx := t.Context()

	callCount := 0
	expectedErr := errors.New("persistent error")
	operation := func(_ context.Context) (interface{}, error) {
		callCount++
		return nil, expectedErr
	}

	result, err := retrier.DoWithResult(ctx, operation)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, int(cfg.MaxRetries), callCount)
}

func TestRetrier_DoWithResult_WithOnRetryCallback(t *testing.T) {
	retryCallbacks := []uint{}

	cfg := Config{
		MaxRetries:    3,
		BaseDelay:     10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		BackoffFactor: 2.0,
		OnRetry: func(n uint, _ error) {
			retryCallbacks = append(retryCallbacks, n)
		},
	}
	retrier := New(cfg)
	ctx := t.Context()

	callCount := 0
	expectedResult := "success"
	operation := func(_ context.Context) (interface{}, error) {
		callCount++
		if callCount < 3 {
			return nil, errors.New("test error")
		}
		return expectedResult, nil
	}

	result, err := retrier.DoWithResult(ctx, operation)

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	assert.Equal(t, 3, callCount)
	assert.Len(t, retryCallbacks, 2)
}

func TestRetrier_WithOp(t *testing.T) {
	cfg := DefaultConfig()
	retrier := New(cfg)

	operationName := "test-operation"
	opRetrier := retrier.WithOp(operationName)

	require.NotNil(t, opRetrier)
	assert.Equal(t, operationName, opRetrier.operationName)
	assert.Equal(t, retrier, opRetrier.retrier)
}

func TestOperationRetrier_Do_Success(t *testing.T) {
	cfg := DefaultConfig()
	retrier := New(cfg)
	ctx := t.Context()

	opRetrier := retrier.WithOp("test-op")

	callCount := 0
	operation := func() error {
		callCount++
		return nil
	}

	err := opRetrier.Do(ctx, operation)

	require.NoError(t, err)
	assert.Equal(t, 1, callCount)
}

func TestOperationRetrier_Do_SuccessAfterRetries(t *testing.T) {
	cfg := DefaultConfig()
	retrier := New(cfg)
	ctx := t.Context()

	opRetrier := retrier.WithOp("test-op")

	callCount := 0
	operation := func() error {
		callCount++
		if callCount < 3 {
			return errors.New("temporary error")
		}
		return nil
	}

	err := opRetrier.Do(ctx, operation)

	require.NoError(t, err)
	assert.Equal(t, 3, callCount)
}

func TestOperationRetrier_Do_AllRetriesFail(t *testing.T) {
	cfg := Config{
		MaxRetries:    3,
		BaseDelay:     10 * time.Millisecond,
		MaxDelay:      100 * time.Millisecond,
		BackoffFactor: 2.0,
	}
	retrier := New(cfg)
	ctx := t.Context()

	opRetrier := retrier.WithOp("test-op")

	callCount := 0
	expectedErr := errors.New("persistent error")
	operation := func() error {
		callCount++
		return expectedErr
	}

	err := opRetrier.Do(ctx, operation)

	require.Error(t, err)
	assert.Equal(t, int(cfg.MaxRetries), callCount)
}

func TestRetrier_Do_RespectMaxDelay(t *testing.T) {
	cfg := Config{
		MaxRetries:    3,
		BaseDelay:     100 * time.Millisecond,
		MaxDelay:      200 * time.Millisecond,
		BackoffFactor: 2.0,
	}
	retrier := New(cfg)
	ctx := t.Context()

	callCount := 0
	operation := func(_ context.Context) error {
		callCount++
		return errors.New("test error")
	}

	start := time.Now()
	err := retrier.Do(ctx, operation)
	elapsed := time.Since(start)

	require.Error(t, err)
	assert.Equal(t, int(cfg.MaxRetries), callCount)
	// With max delay of 200ms and 3 attempts, total time should be less than 1 second
	// (even with backoff, the max delay cap should apply)
	assert.Less(t, elapsed, 1*time.Second)
}

func TestRetrier_Do_ContextDeadline(t *testing.T) {
	cfg := Config{
		MaxRetries:    5,
		BaseDelay:     100 * time.Millisecond,
		MaxDelay:      500 * time.Millisecond,
		BackoffFactor: 2.0,
	}
	retrier := New(cfg)
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()

	callCount := 0
	operation := func(_ context.Context) error {
		callCount++
		return errors.New("test error")
	}

	err := retrier.Do(ctx, operation)

	require.Error(t, err)
	// Should stop due to context timeout, not complete all retries
	assert.Less(t, callCount, int(cfg.MaxRetries))
}
