package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"time"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	// DefaultTTL is the default cache TTL (1 hour).
	DefaultTTL = 1 * time.Hour
	// KeyPrefix is the prefix for all cache keys.
	KeyPrefix = "daca:"
)

// Cache provides caching functionality using PostgreSQL.
type Cache struct {
	store Store
	ttl   time.Duration
}

type Store interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, interface{}, time.Duration) error
	DeletePattern(context.Context, string) error
}

// New creates a new cache service.
func New(store Store) *Cache {
	return &Cache{
		store: store,
		ttl:   DefaultTTL,
	}
}

// Get retrieves a value from cache and unmarshals it into dest.
// Returns true if the value was found in cache, false otherwise.
func (c *Cache) Get(ctx context.Context, key string, dest any) (bool, error) {
	const op = "cache.Cache.Get"

	if c == nil || c.store == nil || context_info.IsE2E(ctx) {
		return false, nil
	}

	data, err := c.store.Get(ctx, key)
	if err != nil {
		logger.Warn(ctx, "Cache get error",
			slog.String("operation", op),
			slog.String("key", key),
			logger.WithError(err))
		return false, nil // Cache errors are non-fatal
	}

	if data == "" {
		return false, nil
	}

	if unmarshalErr := json.Unmarshal([]byte(data), dest); unmarshalErr != nil {
		logger.Warn(ctx, "Cache unmarshal error",
			slog.String("operation", op),
			slog.String("key", key),
			logger.WithError(unmarshalErr))
		return false, nil // Unmarshal errors are non-fatal
	}

	logger.Debug(ctx, "Cache hit",
		slog.String("operation", op), slog.String("key", key))
	return true, nil
}

// Set stores a value in cache after marshaling it to JSON.
func (c *Cache) Set(ctx context.Context, key string, value any) error {
	const op = "cache.Cache.Set"

	if c == nil || c.store == nil || context_info.IsE2E(ctx) {
		return nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		logger.Warn(ctx, "Cache marshal error",
			slog.String("operation", op),
			slog.String("key", key),
			logger.WithError(err))
		return nil // Marshal errors are non-fatal
	}

	if setErr := c.store.Set(ctx, key, string(data), c.ttl); setErr != nil {
		logger.Warn(ctx, "Cache set error",
			slog.String("operation", op),
			slog.String("key", key),
			logger.WithError(setErr))
		return nil // Cache errors are non-fatal
	}

	logger.Debug(ctx, "Cache set",
		slog.String("operation", op), slog.String("key", key))
	return nil
}

// Invalidate deletes all keys matching the given pattern.
func (c *Cache) Invalidate(ctx context.Context, pattern string) error {
	const op = "cache.Cache.Invalidate"

	if c == nil || c.store == nil || context_info.IsE2E(ctx) {
		return nil
	}

	if err := c.store.DeletePattern(ctx, pattern); err != nil {
		logger.Warn(ctx, "Cache invalidation error",
			slog.String("operation", op),
			slog.String("pattern", pattern),
			logger.WithError(err))
		return nil // Cache errors are non-fatal
	}

	logger.Debug(ctx, "Cache invalidated",
		slog.String("operation", op), slog.String("pattern", pattern))
	return nil
}

// InvalidateIndicator invalidates caches for a specific indicator and shared views.
// Every indicator update must clear its own namespace plus visualization and home.
func (c *Cache) InvalidateIndicator(ctx context.Context, indicator string) {
	for _, pattern := range indicatorInvalidationPatterns(indicator) {
		_ = c.Invalidate(ctx, pattern)
	}
}

func indicatorInvalidationPatterns(indicator string) []string {
	return []string{
		KeyPrefix + indicator + ":*",
		KeyPrefix + "visualization:*",
		KeyPrefix + "home:*",
	}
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
