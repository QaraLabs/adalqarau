package retry

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"time"
)

const (
	DefaultMaxRetries      = 3
	DefaultBaseDelayMs     = 100
	DefaultMaxDelaySeconds = 5
	DefaultBackoffFactor   = 2.0

	maxJitter = 100 * time.Millisecond
)

type Config struct {
	MaxRetries    uint
	BaseDelay     time.Duration
	MaxDelay      time.Duration
	BackoffFactor float64
	Jitter        bool
	OnRetry       func(n uint, err error)
	RetryIf       func(error) bool
	DelayForError func(error) time.Duration
}

func DefaultConfig() Config {
	return Config{
		MaxRetries:    DefaultMaxRetries,
		BaseDelay:     DefaultBaseDelayMs * time.Millisecond,
		MaxDelay:      DefaultMaxDelaySeconds * time.Second,
		BackoffFactor: DefaultBackoffFactor,
	}
}

type Retrier struct {
	config Config
}

func New(config Config) *Retrier {
	return &Retrier{config: config}
}

func (r *Retrier) Do(ctx context.Context, operation func(context.Context) error) error {
	const op = "retry.Retrier.Do"

	if err := r.run(ctx, operation); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func DoWithResult[T any](
	ctx context.Context,
	retrier *Retrier,
	operation func(context.Context) (T, error),
) (T, error) {
	const op = "retry.DoWithResult"

	var result T
	err := retrier.run(ctx, func(runCtx context.Context) error {
		var err error
		result, err = operation(runCtx)
		return err
	})
	if err != nil {
		return result, fmt.Errorf("%s: %w", op, err)
	}
	return result, nil
}

func (r *Retrier) run(ctx context.Context, operation func(context.Context) error) error {
	if err := context.Cause(ctx); err != nil {
		return err
	}

	for attempt := uint(0); r.config.MaxRetries == 0 || attempt < r.config.MaxRetries; attempt++ {
		err := operation(ctx)
		if err == nil {
			return nil
		}
		if r.config.RetryIf != nil && !r.config.RetryIf(err) {
			return err
		}
		if r.config.OnRetry != nil {
			r.config.OnRetry(attempt, err)
		}
		if r.config.MaxRetries != 0 && attempt+1 >= r.config.MaxRetries {
			return err
		}
		if waitErr := wait(ctx, r.retryDelay(attempt, err)); waitErr != nil {
			return waitErr
		}
	}
	return nil
}

func (r *Retrier) retryDelay(attempt uint, err error) time.Duration {
	delay := r.delay(attempt)
	if r.config.DelayForError != nil {
		if errorDelay := r.config.DelayForError(err); errorDelay > delay {
			return errorDelay
		}
	}
	return delay
}

func (r *Retrier) delay(attempt uint) time.Duration {
	factor := r.config.BackoffFactor
	if factor <= 0 {
		factor = DefaultBackoffFactor
	}
	delayValue := float64(r.config.BaseDelay) * math.Pow(factor, float64(attempt))
	if r.config.MaxDelay > 0 && delayValue >= float64(r.config.MaxDelay) {
		return r.config.MaxDelay
	}
	if delayValue >= float64(math.MaxInt64) {
		return time.Duration(math.MaxInt64)
	}
	delay := time.Duration(delayValue)
	if r.config.Jitter {
		delay += time.Duration(rand.Int64N(int64(maxJitter)))
	}
	if r.config.MaxDelay > 0 && delay > r.config.MaxDelay {
		return r.config.MaxDelay
	}
	return delay
}

func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}
