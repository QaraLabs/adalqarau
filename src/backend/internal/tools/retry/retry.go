package retry

import (
	"context"
	"fmt"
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
	Jitter        bool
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

// Do executes an operation with retry logic.
func (r *Retrier) Do(ctx context.Context, operation func(context.Context) error) error {
	const op = "retry.Retrier.Do"

	delayType := retry.BackOffDelay
	if r.config.Jitter {
		delayType = retry.CombineDelay(retry.BackOffDelay, retry.RandomDelay)
	}
	options := []retry.Option{
		retry.Attempts(r.config.MaxRetries),
		retry.Delay(r.config.BaseDelay),
		retry.MaxDelay(r.config.MaxDelay),
		retry.DelayType(delayType),
		retry.Context(ctx),
	}

	if r.config.OnRetry != nil {
		options = append(options, retry.OnRetry(r.config.OnRetry))
	}

	if err := retry.Do(func() error {
		return operation(ctx)
	}, options...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// DoWithResult executes an operation that returns a result with retry logic.
func (r *Retrier) DoWithResult(
	ctx context.Context,
	operation func(context.Context) (interface{}, error),
) (interface{}, error) {
	const op = "retry.Retrier.DoWithResult"

	var result interface{}

	delayType := retry.BackOffDelay
	if r.config.Jitter {
		delayType = retry.CombineDelay(retry.BackOffDelay, retry.RandomDelay)
	}
	options := []retry.Option{
		retry.Attempts(r.config.MaxRetries),
		retry.Delay(r.config.BaseDelay),
		retry.MaxDelay(r.config.MaxDelay),
		retry.DelayType(delayType),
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
	if err != nil {
		return result, fmt.Errorf("%s: %w", op, err)
	}

	return result, nil
}
