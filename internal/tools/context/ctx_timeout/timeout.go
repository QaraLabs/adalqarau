package ctx_timeout

import (
	"context"
	"time"
)

// Default timeout values for different operations.
const (
	DefaultDatabaseTimeout = 30 * time.Second
	DefaultS3Timeout       = 60 * time.Second
	DefaultVaultTimeout    = 15 * time.Second
	DefaultTelegramTimeout = 30 * time.Second
)

// WithDatabaseTimeout wraps context with default database operation timeout.
func WithDatabaseTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, DefaultDatabaseTimeout)
}

// WithS3Timeout wraps context with default S3 operation timeout.
func WithS3Timeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, DefaultS3Timeout)
}

// WithVaultTimeout wraps context with default Vault operation timeout.
func WithVaultTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, DefaultVaultTimeout)
}

// WithTelegramTimeout wraps context with default Telegram API timeout.
func WithTelegramTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, DefaultTelegramTimeout)
}

// WithCustomTimeout wraps context with custom timeout.
func WithCustomTimeout(
	ctx context.Context,
	timeout time.Duration,
) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, timeout)
}

// ExecuteFunc is a generic function type that takes a context and returns an error.
type ExecuteFunc func(context.Context) error

// WithTimeoutExecute is a helper function that automatically applies timeout and executes the function.
func WithTimeoutExecute(ctx context.Context, timeout time.Duration, fn ExecuteFunc) error {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return fn(ctxWithTimeout)
}

// ExecuteWithDatabaseTimeout executes function with database timeout automatically applied.
func ExecuteWithDatabaseTimeout(ctx context.Context, fn ExecuteFunc) error {
	return WithTimeoutExecute(ctx, DefaultDatabaseTimeout, fn)
}

// ExecuteWithS3Timeout executes function with S3 timeout automatically applied.
func ExecuteWithS3Timeout(ctx context.Context, fn ExecuteFunc) error {
	return WithTimeoutExecute(ctx, DefaultS3Timeout, fn)
}

// ExecuteWithVaultTimeout executes function with Vault timeout automatically applied.
func ExecuteWithVaultTimeout(ctx context.Context, fn ExecuteFunc) error {
	return WithTimeoutExecute(ctx, DefaultVaultTimeout, fn)
}

// ExecuteWithTelegramTimeout executes function with Telegram timeout automatically applied.
func ExecuteWithTelegramTimeout(ctx context.Context, fn ExecuteFunc) error {
	return WithTimeoutExecute(ctx, DefaultTelegramTimeout, fn)
}

// ExecuteFuncWithResult is a generic function type that takes a context and returns a result and error.
type ExecuteFuncWithResult[T any] func(context.Context) (T, error)

// WithTimeoutExecuteResult is a helper function that automatically applies timeout and executes the function returning a result.
func WithTimeoutExecuteResult[T any](
	ctx context.Context,
	timeout time.Duration,
	fn ExecuteFuncWithResult[T],
) (T, error) {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return fn(ctxWithTimeout)
}

// ExecuteWithDatabaseTimeoutResult executes function with database timeout automatically applied, returning a result.
func ExecuteWithDatabaseTimeoutResult[T any](
	ctx context.Context,
	fn ExecuteFuncWithResult[T],
) (T, error) {
	return WithTimeoutExecuteResult(ctx, DefaultDatabaseTimeout, fn)
}

// ExecuteWithS3TimeoutResult executes function with S3 timeout automatically applied, returning a result.
func ExecuteWithS3TimeoutResult[T any](
	ctx context.Context,
	fn ExecuteFuncWithResult[T],
) (T, error) {
	return WithTimeoutExecuteResult(ctx, DefaultS3Timeout, fn)
}

// ExecuteWithVaultTimeoutResult executes function with Vault timeout automatically applied, returning a result.
func ExecuteWithVaultTimeoutResult[T any](
	ctx context.Context,
	fn ExecuteFuncWithResult[T],
) (T, error) {
	return WithTimeoutExecuteResult(ctx, DefaultVaultTimeout, fn)
}

// ExecuteWithTelegramTimeoutResult executes function with Telegram timeout automatically applied, returning a result.
func ExecuteWithTelegramTimeoutResult[T any](
	ctx context.Context,
	fn ExecuteFuncWithResult[T],
) (T, error) {
	return WithTimeoutExecuteResult(ctx, DefaultTelegramTimeout, fn)
}
