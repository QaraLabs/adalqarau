package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	valkeyAdapter "github.com/DACA-Project/daca/src/backend/internal/adapter/valkey"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

const (
	// DefaultTTL is the default cache TTL (1 hour).
	DefaultTTL = 1 * time.Hour
	// KeyPrefix is the prefix for all cache keys.
	KeyPrefix = "daca:"
)

// Cache provides caching functionality using Valkey.
type Cache struct {
	valkey *valkeyAdapter.Client
	ttl    time.Duration
}

// New creates a new cache service.
func New(valkey *valkeyAdapter.Client) *Cache {
	return &Cache{
		valkey: valkey,
		ttl:    DefaultTTL,
	}
}

// Get retrieves a value from cache and unmarshals it into dest.
// Returns true if the value was found in cache, false otherwise.
func (c *Cache) Get(ctx context.Context, key string, dest any) (bool, error) {
	if c == nil || c.valkey == nil {
		return false, nil
	}

	data, err := c.valkey.Get(ctx, key)
	if err != nil {
		logger.Warn(ctx, "Cache get error",
			logger.WithString("key", key),
			logger.WithError(err))
		return false, nil // Cache errors are non-fatal
	}

	if data == "" {
		return false, nil
	}

	if unmarshalErr := json.Unmarshal([]byte(data), dest); unmarshalErr != nil {
		logger.Warn(ctx, "Cache unmarshal error",
			logger.WithString("key", key),
			logger.WithError(unmarshalErr))
		return false, nil // Unmarshal errors are non-fatal
	}

	logger.Debug(ctx, "Cache hit", logger.WithString("key", key))
	return true, nil
}

// Set stores a value in cache after marshaling it to JSON.
func (c *Cache) Set(ctx context.Context, key string, value any) error {
	if c == nil || c.valkey == nil {
		return nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		logger.Warn(ctx, "Cache marshal error",
			logger.WithString("key", key),
			logger.WithError(err))
		return nil // Marshal errors are non-fatal
	}

	if setErr := c.valkey.Set(ctx, key, string(data), c.ttl); setErr != nil {
		logger.Warn(ctx, "Cache set error",
			logger.WithString("key", key),
			logger.WithError(setErr))
		return nil // Cache errors are non-fatal
	}

	logger.Debug(ctx, "Cache set", logger.WithString("key", key))
	return nil
}

// Invalidate deletes all keys matching the given pattern.
func (c *Cache) Invalidate(ctx context.Context, pattern string) error {
	if c == nil || c.valkey == nil {
		return nil
	}

	if err := c.valkey.DeletePattern(ctx, pattern); err != nil {
		logger.Warn(ctx, "Cache invalidation error",
			logger.WithString("pattern", pattern),
			logger.WithError(err))
		return nil // Cache errors are non-fatal
	}

	logger.Debug(ctx, "Cache invalidated", logger.WithString("pattern", pattern))
	return nil
}

// GenerateKey creates a cache key from a prefix and parameters.
// The key format is: daca:{prefix}:{hash}
// where hash is SHA256 of JSON-serialized params.
func GenerateKey(prefix string, params any) string {
	data, err := json.Marshal(params)
	if err != nil {
		// Fallback to empty hash if marshal fails
		return KeyPrefix + prefix + ":default"
	}

	hash := sha256.Sum256(data)
	return KeyPrefix + prefix + ":" + hex.EncodeToString(hash[:8])
}
