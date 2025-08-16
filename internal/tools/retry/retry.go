package retry

import (
	"context"
	"time"

	"github.com/avast/retry-go/v4"
)

const (
	// DefaultMaxRetries is the default number of retry attempts.
	DefaultMaxRetries = 3
	// DefaultBaseDelayMs is the default base delay in milliseconds.
	DefaultBaseDelayMs = 100
	// DefaultMaxDelaySeconds is the default maximum delay in seconds.
	DefaultMaxDelaySeconds = 5
	// DefaultBackoffFactor is the default backoff factor for exponential backoff.
	DefaultBackoffFactor = 2.0
)

// Config holds configuration for retry operations.
type Config struct {
	MaxRetries    uint
	BaseDelay     time.Duration
	MaxDelay      time.Duration
	BackoffFactor float64
	OnRetry       func(n uint, err error)
}

// DefaultConfig returns a default configuration.
func DefaultConfig() Config {
	return Config{
		MaxRetries:    DefaultMaxRetries,
		BaseDelay:     DefaultBaseDelayMs * time.Millisecond,
		MaxDelay:      DefaultMaxDelaySeconds * time.Second,
		BackoffFactor: DefaultBackoffFactor,
	}
}

// Retrier provides retry functionality.
type Retrier struct {
	config Config
}

// New creates a new Retrier with the specified configuration.
func New(config Config) *Retrier {
	return &Retrier{config: config}
}

// NewWithDefaults creates a new Retrier with default configuration.
func NewWithDefaults() *Retrier {
	return New(DefaultConfig())
}

// Do executes an operation with retry logic.
func (r *Retrier) Do(ctx context.Context, operation func(context.Context) error) error {
	options := []retry.Option{
		retry.Attempts(r.config.MaxRetries),
		retry.Delay(r.config.BaseDelay),
		retry.MaxDelay(r.config.MaxDelay),
		retry.DelayType(retry.BackOffDelay),
		retry.Context(ctx),
	}

	if r.config.OnRetry != nil {
		options = append(options, retry.OnRetry(r.config.OnRetry))
	}

	return retry.Do(func() error {
		return operation(ctx)
	}, options...)
}

// DoWithResult executes an operation that returns a result with retry logic.
func (r *Retrier) DoWithResult(
	ctx context.Context,
	operation func(context.Context) (interface{}, error),
) (interface{}, error) {
	var result interface{}

	options := []retry.Option{
		retry.Attempts(r.config.MaxRetries),
		retry.Delay(r.config.BaseDelay),
		retry.MaxDelay(r.config.MaxDelay),
		retry.DelayType(retry.BackOffDelay),
		retry.Context(ctx),
	}

	if r.config.OnRetry != nil {
		options = append(options, retry.OnRetry(r.config.OnRetry))
	}

	err := retry.Do(func() error {
		var err error
		result, err = operation(ctx)
		return err
	}, options...)

	return result, err
}

// OperationRetrier handles retries for a specific operation (backward compatibility).
type OperationRetrier struct {
	retrier       *Retrier
	operationName string
}

// WithOp returns a retrier configured for a specific operation (backward compatibility).
func (r *Retrier) WithOp(operationName string) *OperationRetrier {
	return &OperationRetrier{
		retrier:       r,
		operationName: operationName,
	}
}

// Do executes the operation with retry logic.
func (or *OperationRetrier) Do(ctx context.Context, operation func() error) error {
	return or.retrier.Do(ctx, func(_ context.Context) error {
		return operation()
	})
}

// Operation represents a function that can be retried (backward compatibility).
type Operation func() error
