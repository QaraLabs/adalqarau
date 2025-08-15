package retry

import (
	"context"
	"time"

	"github.com/slok/goresilience"
	"github.com/slok/goresilience/bulkhead"
	"github.com/slok/goresilience/circuitbreaker"
	"github.com/slok/goresilience/retry"
	"github.com/slok/goresilience/timeout"
)

const (
	defaultMaxRetries           = 3
	defaultBaseDelay            = 100 * time.Millisecond
	defaultMaxDelay             = 5 * time.Second
	defaultBackoffFactor        = 2.0
	defaultUseBackoff           = true
	defaultEnableCircuitBreaker = true
	defaultCBFailureThreshold   = 5
	defaultCBRecoveryTimeout    = 30 * time.Second
	defaultCBSuccessThreshold   = 3
	defaultEnableTimeout        = true
	defaultTimeout              = 30 * time.Second
	defaultEnableBulkhead       = false
	defaultBulkheadWorkers      = 10
	defaultBulkheadQueueLen     = 100
)

// Config holds configuration for retry and resilience patterns.
type Config struct {
	// Retry configuration
	MaxRetries    int
	BaseDelay     time.Duration
	MaxDelay      time.Duration
	BackoffFactor float64
	UseBackoff    bool

	// Circuit breaker configuration
	EnableCircuitBreaker bool
	CBFailureThreshold   uint64
	CBRecoveryTimeout    time.Duration
	CBSuccessThreshold   uint64

	// Timeout configuration
	EnableTimeout bool
	Timeout       time.Duration

	// Bulkhead configuration
	EnableBulkhead   bool
	BulkheadWorkers  int
	BulkheadQueueLen int
}

// DefaultConfig returns a default configuration.
func DefaultConfig() Config {
	return Config{
		MaxRetries:           defaultMaxRetries,
		BaseDelay:            defaultBaseDelay,
		MaxDelay:             defaultMaxDelay,
		BackoffFactor:        defaultBackoffFactor,
		UseBackoff:           defaultUseBackoff,
		EnableCircuitBreaker: defaultEnableCircuitBreaker,
		CBFailureThreshold:   defaultCBFailureThreshold,
		CBRecoveryTimeout:    defaultCBRecoveryTimeout,
		CBSuccessThreshold:   defaultCBSuccessThreshold,
		EnableTimeout:        defaultEnableTimeout,
		Timeout:              defaultTimeout,
		EnableBulkhead:       defaultEnableBulkhead,
		BulkheadWorkers:      defaultBulkheadWorkers,
		BulkheadQueueLen:     defaultBulkheadQueueLen,
	}
}

// Retrier provides retry functionality with circuit breaker support using goresilience.
type Retrier struct {
	runner goresilience.Runner
	config Config
}

// New creates a new Retrier with the specified configuration.
func New(config Config) *Retrier {
	var middlewares []goresilience.Middleware

	// Add timeout middleware if enabled
	if config.EnableTimeout {
		timeoutConfig := timeout.Config{
			Timeout: config.Timeout,
		}
		middlewares = append(middlewares, timeout.NewMiddleware(timeoutConfig))
	}

	// Add circuit breaker middleware if enabled
	if config.EnableCircuitBreaker {
		cbConfig := circuitbreaker.Config{
			ErrorPercentThresholdToOpen:  50, //nolint:mnd // Open circuit if 50% of requests fail
			MinimumRequestToOpen:         int(config.CBFailureThreshold),
			SuccessfulRequiredOnHalfOpen: int(config.CBSuccessThreshold),
			WaitDurationInOpenState:      config.CBRecoveryTimeout,
		}
		middlewares = append(middlewares, circuitbreaker.NewMiddleware(cbConfig))
	}

	// Add retry middleware
	retryConfig := retry.Config{
		Times:    config.MaxRetries,
		WaitBase: config.BaseDelay,
	}
	middlewares = append(middlewares, retry.NewMiddleware(retryConfig))

	// Add bulkhead middleware if enabled
	if config.EnableBulkhead {
		bulkheadConfig := bulkhead.Config{
			Workers:     config.BulkheadWorkers,
			MaxWaitTime: 1 * time.Second,
		}
		middlewares = append(middlewares, bulkhead.NewMiddleware(bulkheadConfig))
	}

	// Create the runner with all middlewares
	runner := goresilience.RunnerChain(middlewares...)

	return &Retrier{
		runner: runner,
		config: config,
	}
}

// NewWithDefaults creates a new Retrier with default configuration.
func NewWithDefaults() *Retrier {
	return New(DefaultConfig())
}

// Do executes an operation with retry logic and circuit breaker.
func (r *Retrier) Do(ctx context.Context, operation func(context.Context) error) error {
	return r.runner.Run(ctx, func(ctx context.Context) error {
		return operation(ctx)
	})
}

// DoWithResult executes an operation that returns a result with retry logic and circuit breaker.
func (r *Retrier) DoWithResult(
	ctx context.Context,
	operation func(context.Context) (interface{}, error),
) (interface{}, error) {
	var result interface{}
	err := r.runner.Run(ctx, func(ctx context.Context) error {
		var operationErr error
		result, operationErr = operation(ctx)
		return operationErr
	})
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
