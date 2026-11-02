package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
)

const (
	// DefaultTTL is the default cache TTL (1 hour).
	DefaultTTL = 1 * time.Hour
	// KeyPrefix is the prefix for all cache keys.
	KeyPrefix = "daca:"
)

// Cache provides caching functionality using PostgreSQL.
type Cache struct {
	logger *slog.Logger
	store  Store
	ttl    time.Duration
}

type Store interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, any, time.Duration) error
	DeletePattern(context.Context, string) error
}

// New creates a new cache service.
func New(logger *slog.Logger, store Store) *Cache {
	return &Cache{
		logger: logging.Required(logger),
		store:  store,
		ttl:    DefaultTTL,
	}
}

// Get retrieves a value from cache and unmarshals it into dest.
// It reports whether a value was found. A cache failure is logged and
// reported as a miss: the cache only ever saves work.
func (c *Cache) Get(ctx context.Context, key string, dest any) bool {
	const op = "cache.Cache.Get"

	if c == nil || c.store == nil {
		return false
	}

	data, err := c.store.Get(ctx, key)
	if err != nil {
		c.logger.WarnContext(ctx, "Cache get error",
			slog.String("operation", op),
			slog.String("key", key),
			logging.WithError(err))
		return false // Cache errors are non-fatal
	}

	if data == "" {
		return false
	}

	if unmarshalErr := json.Unmarshal([]byte(data), dest); unmarshalErr != nil {
		c.logger.WarnContext(ctx, "Cache unmarshal error",
			slog.String("operation", op),
			slog.String("key", key),
			logging.WithError(unmarshalErr))
		return false // Unmarshal errors are non-fatal
	}

	c.logger.DebugContext(ctx, "Cache hit",
		slog.String("operation", op), slog.String("key", key))
	return true
}

// Set stores a value in cache after marshaling it to JSON.
func (c *Cache) Set(ctx context.Context, key string, value any) {
	const op = "cache.Cache.Set"

	if c == nil || c.store == nil {
		return
	}

	data, err := json.Marshal(value)
	if err != nil {
		c.logger.WarnContext(ctx, "Cache marshal error",
			slog.String("operation", op),
			slog.String("key", key),
			logging.WithError(err))
		return
	}

	if setErr := c.store.Set(ctx, key, string(data), c.ttl); setErr != nil {
		c.logger.WarnContext(ctx, "Cache set error",
			slog.String("operation", op),
			slog.String("key", key),
			logging.WithError(setErr))
		return
	}

	c.logger.DebugContext(ctx, "Cache set",
		slog.String("operation", op), slog.String("key", key))
}

// Invalidate deletes all keys matching the given pattern.
func (c *Cache) Invalidate(ctx context.Context, pattern string) {
	const op = "cache.Cache.Invalidate"

	if c == nil || c.store == nil {
		return
	}

	if err := c.store.DeletePattern(ctx, pattern); err != nil {
		c.logger.WarnContext(ctx, "Cache invalidation error",
			slog.String("operation", op),
			slog.String("pattern", pattern),
			logging.WithError(err))
		return
	}

	c.logger.DebugContext(ctx, "Cache invalidated",
		slog.String("operation", op), slog.String("pattern", pattern))
}

// IndicatorNamespaces are the cache namespaces of indicator reads. A new
// published build makes all of them stale.
var IndicatorNamespaces = []string{
	"super_dumping",
	"minimal_dumping",
	"accelerated_payments",
	"contract_sum_increase",
	"partnership_intensity",
	"joint_bidders",
}

// InvalidateIndicator invalidates caches for a specific indicator and shared views.
// Every indicator update must clear its own namespace plus visualization and home.
func (c *Cache) InvalidateIndicator(ctx context.Context, indicator string) {
	for _, pattern := range indicatorInvalidationPatterns(indicator) {
		c.Invalidate(ctx, pattern)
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
