package retrier

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/sony/gobreaker/v2"
)

// Default configuration constants.
const (
	DefaultMaxRetries        = 3
	DefaultBaseDelayMs       = 100
	DefaultMaxDelaySeconds   = 5
	DefaultBackoffFactor     = 2.0
	DefaultCBMaxRequests     = 3
	DefaultCBTimeoutSeconds  = 30
	DefaultCBIntervalSeconds = 10
	DefaultCBRatio           = 0.6
)

// Operation represents a function that can be retried.
type Operation func() error

// Option represents a function that modifies the configuration.
type Option func(*Config)

// Retrier provides retry functionality with circuit breaker support.
type Retrier struct {
	globalConfig *Config
	opConfigs    map[string]*Config
	breakers     map[string]*gobreaker.CircuitBreaker[any]
	mu           sync.RWMutex
}

// Config holds configuration for retry logic and circuit breaker.
type Config struct {
	// Retry configuration
	MaxRetries    int
	BaseDelay     time.Duration
	MaxDelay      time.Duration
	BackoffFactor float64
	UseBackoff    bool
	OnError       func(err error, attempt int) bool

	// Circuit breaker configuration
	EnableCircuitBreaker bool
	CBMaxRequests        uint32
	CBTimeout            time.Duration
	CBInterval           time.Duration
	CBRatio              float64
}

// DefaultConfig returns a default configuration.
func DefaultConfig() *Config {
	return &Config{
		MaxRetries:           DefaultMaxRetries,
		BaseDelay:            DefaultBaseDelayMs * time.Millisecond,
		MaxDelay:             DefaultMaxDelaySeconds * time.Second,
		BackoffFactor:        DefaultBackoffFactor,
		UseBackoff:           true,
		EnableCircuitBreaker: true,
		CBMaxRequests:        DefaultCBMaxRequests,
		CBTimeout:            DefaultCBTimeoutSeconds * time.Second,
		CBInterval:           DefaultCBIntervalSeconds * time.Second,
		CBRatio:              DefaultCBRatio,
	}
}

// New creates a new Retrier with default configuration.
func New(opts ...Option) *Retrier {
	config := DefaultConfig()
	for _, opt := range opts {
		opt(config)
	}

	return &Retrier{
		globalConfig: config,
		opConfigs:    make(map[string]*Config),
		breakers:     make(map[string]*gobreaker.CircuitBreaker[any]),
	}
}

// WithOp returns a retrier configured for a specific operation.
func (r *Retrier) WithOp(operationName string, opts ...Option) *OperationRetrier {
	config := r.getConfigForOp(operationName, opts...)

	var breaker *gobreaker.CircuitBreaker[any]
	if config.EnableCircuitBreaker {
		breaker = r.getOrCreateBreaker(operationName, config)
	}

	return &OperationRetrier{
		operationName: operationName,
		config:        config,
		breaker:       breaker,
	}
}

// Do executes an operation with the global configuration.
func (r *Retrier) Do(ctx context.Context, operation Operation) error {
	return r.WithOp("default").Do(ctx, operation)
}

// getConfigForOp returns configuration for specific operation, merging with global config.
func (r *Retrier) getConfigForOp(operationName string, opts ...Option) *Config {
	// Start with global config as base
	config := *r.globalConfig

	// Apply operation-specific config if exists
	r.mu.RLock()
	if opConfig, exists := r.opConfigs[operationName]; exists {
		mergeConfigs(&config, opConfig)
	}
	r.mu.RUnlock()

	// Apply provided options
	for _, opt := range opts {
		opt(&config)
	}

	// Store the final config for this operation
	r.mu.Lock()
	r.opConfigs[operationName] = &config
	r.mu.Unlock()

	return &config
}

// mergeConfigs merges source config into target config (non-zero values only).
func mergeConfigs(target, source *Config) {
	if source.MaxRetries != 0 {
		target.MaxRetries = source.MaxRetries
	}
	if source.BaseDelay != 0 {
		target.BaseDelay = source.BaseDelay
	}
	if source.MaxDelay != 0 {
		target.MaxDelay = source.MaxDelay
	}
	if source.BackoffFactor != 0 {
		target.BackoffFactor = source.BackoffFactor
	}
	if source.OnError != nil {
		target.OnError = source.OnError
	}
	if source.CBMaxRequests != 0 {
		target.CBMaxRequests = source.CBMaxRequests
	}
	if source.CBTimeout != 0 {
		target.CBTimeout = source.CBTimeout
	}
	if source.CBInterval != 0 {
		target.CBInterval = source.CBInterval
	}
	if source.CBRatio != 0 {
		target.CBRatio = source.CBRatio
	}
}

// getOrCreateBreaker returns or creates a circuit breaker for the operation.
func (r *Retrier) getOrCreateBreaker(
	operationName string,
	config *Config,
) *gobreaker.CircuitBreaker[any] {
	r.mu.RLock()
	if breaker, exists := r.breakers[operationName]; exists {
		r.mu.RUnlock()
		return breaker
	}
	r.mu.RUnlock()

	r.mu.Lock()
	defer r.mu.Unlock()

	// Double-check pattern in case another goroutine created it
	if breaker, exists := r.breakers[operationName]; exists {
		return breaker
	}

	settings := gobreaker.Settings{
		Name:        fmt.Sprintf("retrier-%s", operationName),
		MaxRequests: config.CBMaxRequests,
		Timeout:     config.CBTimeout,
		Interval:    config.CBInterval,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= config.CBMaxRequests && failureRatio >= config.CBRatio
		},
	}

	breaker := gobreaker.NewCircuitBreaker[any](settings)
	r.breakers[operationName] = breaker

	return breaker
}

// OperationRetrier handles retries for a specific operation.
type OperationRetrier struct {
	operationName string
	config        *Config
	breaker       *gobreaker.CircuitBreaker[any]
}

// Do execute the operation with retry logic and circuit breaker.
func (or *OperationRetrier) Do(ctx context.Context, operation Operation) error {
	if or.breaker != nil {
		_, err := or.breaker.Execute(func() (any, error) {
			return nil, or.executeWithRetry(ctx, operation)
		})
		return err
	}

	return or.executeWithRetry(ctx, operation)
}

// executeWithRetry performs the retry logic.
func (or *OperationRetrier) executeWithRetry(ctx context.Context, operation Operation) error {
	var lastErr error

	for attempt := 0; attempt <= or.config.MaxRetries; attempt++ {
		if ctx.Err() != nil {
			return fmt.Errorf("context cancelled: %w", ctx.Err())
		}

		err := operation()
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if we should continue retrying
		if or.config.OnError != nil && !or.config.OnError(err, attempt+1) {
			break
		}

		// Don't delay after the last attempt
		if attempt == or.config.MaxRetries {
			break
		}

		// Calculate delay
		delay := or.calculateDelay(attempt)
		if delay > 0 {
			select {
			case <-ctx.Done():
				return fmt.Errorf("context cancelled during delay: %w", ctx.Err())
			case <-time.After(delay):
			}
		}
	}

	return fmt.Errorf("operation %s failed after %d attempts: %w",
		or.operationName, or.config.MaxRetries+1, lastErr)
}

// calculateDelay calculates the delay for the given attempt.
func (or *OperationRetrier) calculateDelay(attempt int) time.Duration {
	if !or.config.UseBackoff {
		return or.config.BaseDelay
	}

	// Exponential backoff with jitter
	delay := float64(or.config.BaseDelay) * math.Pow(or.config.BackoffFactor, float64(attempt))

	// Apply max delay limit
	if time.Duration(delay) > or.config.MaxDelay {
		delay = float64(or.config.MaxDelay)
	}

	return time.Duration(delay)
}
