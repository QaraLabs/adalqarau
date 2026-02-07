package valkey

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/DACA-Project/daca/src/backend/config"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	"github.com/redis/go-redis/v9"
)

const (
	loggerPasswordLength = 4
	defaultDialTimeout   = 5 * time.Second
	defaultReadTimeout   = 3 * time.Second
	defaultWriteTimeout  = 3 * time.Second
)

type Client struct {
	client *redis.Client
}

func NewClient(ctx context.Context, cfg config.ConfigValkey) (*Client, error) {
	logger.Info(
		ctx,
		"Creating Valkey client",
		logger.WithString("address", cfg.Address),
		logger.WithInt("db", cfg.Db),
		logger.WithString(
			"password",
			cfg.Password[:min(len(cfg.Password), loggerPasswordLength)]+"...",
		),
	)

	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Address,
		Password:     cfg.Password,
		DB:           cfg.Db,
		MaxRetries:   cfg.MaxRetries,
		PoolSize:     cfg.PoolSize,
		DialTimeout:  defaultDialTimeout,
		ReadTimeout:  defaultReadTimeout,
		WriteTimeout: defaultWriteTimeout,
	})

	// Test connection
	if err := client.Ping(ctx).Err(); err != nil {
		logger.Error(ctx, "Failed to ping Valkey", logger.WithError(err))
		return nil, fmt.Errorf("failed to ping Valkey: %w", err)
	}

	logger.Info(ctx, "Valkey client created successfully")

	return &Client{
		client: client,
	}, nil
}

// Set stores a value with an expiration time.
func (c *Client) Set(
	ctx context.Context,
	key string,
	value interface{},
	expiration time.Duration,
) error {
	logger.Debug(ctx, "Setting key in Valkey",
		logger.WithString("key", key),
		logger.WithString("expiration", expiration.String()))

	if err := c.client.Set(ctx, key, value, expiration).Err(); err != nil {
		logger.Error(ctx, "Failed to set key in Valkey",
			logger.WithError(err),
			logger.WithString("key", key))
		return fmt.Errorf("failed to set key %s: %w", key, err)
	}

	logger.Debug(ctx, "Successfully set key in Valkey",
		logger.WithString("key", key))

	return nil
}

// Get retrieves a value by key.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	logger.Debug(ctx, "Getting key from Valkey",
		logger.WithString("key", key))

	val, err := c.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		logger.Debug(ctx, "Key not found in Valkey",
			logger.WithString("key", key))
		return "", nil
	}
	if err != nil {
		logger.Error(ctx, "Failed to get key from Valkey",
			logger.WithError(err),
			logger.WithString("key", key))
		return "", fmt.Errorf("failed to get key %s: %w", key, err)
	}

	logger.Debug(ctx, "Successfully retrieved key from Valkey",
		logger.WithString("key", key))

	return val, nil
}

// Exists checks if a key exists.
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	logger.Debug(ctx, "Checking if key exists in Valkey",
		logger.WithString("key", key))

	count, err := c.client.Exists(ctx, key).Result()
	if err != nil {
		logger.Error(ctx, "Failed to check key existence in Valkey",
			logger.WithError(err),
			logger.WithString("key", key))
		return false, fmt.Errorf("failed to check key existence %s: %w", key, err)
	}

	exists := count > 0
	logger.Debug(ctx, "Key existence check complete",
		logger.WithString("key", key),
		logger.WithBool("exists", exists))

	return exists, nil
}

// Delete removes a key.
func (c *Client) Delete(ctx context.Context, key string) error {
	logger.Debug(ctx, "Deleting key from Valkey",
		logger.WithString("key", key))

	if err := c.client.Del(ctx, key).Err(); err != nil {
		logger.Error(ctx, "Failed to delete key from Valkey",
			logger.WithError(err),
			logger.WithString("key", key))
		return fmt.Errorf("failed to delete key %s: %w", key, err)
	}

	logger.Debug(ctx, "Successfully deleted key from Valkey",
		logger.WithString("key", key))

	return nil
}

// DeletePattern deletes all keys matching a pattern.
func (c *Client) DeletePattern(ctx context.Context, pattern string) error {
	logger.Debug(ctx, "Deleting keys by pattern from Valkey",
		logger.WithString("pattern", pattern))

	iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		if err := c.client.Del(ctx, iter.Val()).Err(); err != nil {
			logger.Error(ctx, "Failed to delete key during pattern deletion",
				logger.WithError(err),
				logger.WithString("key", iter.Val()))
			return fmt.Errorf("failed to delete key %s: %w", iter.Val(), err)
		}
	}

	if err := iter.Err(); err != nil {
		logger.Error(ctx, "Failed during pattern scan",
			logger.WithError(err),
			logger.WithString("pattern", pattern))
		return fmt.Errorf("failed to scan pattern %s: %w", pattern, err)
	}

	logger.Debug(ctx, "Successfully deleted keys by pattern from Valkey",
		logger.WithString("pattern", pattern))

	return nil
}

// HealthCheck verifies the connection to Valkey.
func (c *Client) HealthCheck(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("valkey health check failed: %w", err)
	}
	return nil
}

// Close closes the Valkey client connection.
func (c *Client) Close() error {
	return c.client.Close()
}
