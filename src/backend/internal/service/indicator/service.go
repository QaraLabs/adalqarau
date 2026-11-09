// Package indicator holds the one path of the table-style indicators: a list
// with its count, the filter values, and the freshness. An indicator declares
// its cache keys and enrichment here, and keeps only what is truly its own.
package indicator

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

// Repository reads one indicator's table.
type Repository[T any] interface {
	List(context.Context, export.GetIndicatorFilter) ([]T, error)
	// Stream reads every row the filter matches in the order of List, in
	// batches of up to the given size.
	Stream(context.Context, export.GetIndicatorFilter, int, func([]T) error) error
	Count(context.Context, export.GetIndicatorFilter) (int64, error)
	AvailableYears(context.Context) ([]int32, error)
	AvailableTradeMethods(context.Context) ([]string, error)
	LastUpdatedAt(context.Context) (*time.Time, error)
}

// Keys are the cache key prefixes of an indicator's reads. An empty prefix
// leaves that read uncached. Prefixes start with the indicator's namespace, so
// that a published build invalidates them, and belong to one indicator only.
//
// A list prefix names the shape of its entry, page: bump its version when the
// shape changes. An entry of another shape can decode without error into an
// empty page with a non-zero count.
type Keys struct {
	List         string
	Years        string
	TradeMethods string
}

// Spec declares one indicator.
type Spec[T any] struct {
	// Name identifies the indicator in wrapped errors.
	Name string
	Keys Keys
	// Enrich completes the rows of a list. Nil leaves them as they were read.
	// Its result is what gets cached.
	Enrich func(context.Context, []T) ([]T, error)
}

// Service serves one indicator. The cache may be nil: exports read without one.
type Service[T any] struct {
	repository Repository[T]
	cache      *cache.Cache
	spec       Spec[T]
}

// New returns the service of the declared indicator.
func New[T any](repository Repository[T], cache *cache.Cache, spec Spec[T]) *Service[T] {
	return &Service[T]{repository: repository, cache: cache, spec: spec}
}

// page is a list's cache entry.
type page[T any] struct {
	Items []T
	Count int64
}

// List returns the rows the filter asks for and the number of rows matching it.
func (s *Service[T]) List(ctx context.Context, filter export.GetIndicatorFilter) ([]T, int64, error) {
	key := s.key(s.spec.Keys.List, filter)
	var cached page[T]
	if key != "" && s.cache.Get(ctx, key, &cached) {
		return cached.Items, cached.Count, nil
	}

	items, err := s.repository.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: list: %w", s.spec.Name, err)
	}
	if s.spec.Enrich != nil {
		if items, err = s.spec.Enrich(ctx, items); err != nil {
			return nil, 0, fmt.Errorf("%s: enrich: %w", s.spec.Name, err)
		}
	}
	total, err := s.repository.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: count: %w", s.spec.Name, err)
	}

	if key != "" {
		s.cache.Set(ctx, key, page[T]{Items: items, Count: total})
	}
	return items, total, nil
}

// Stream hands on every row the filter matches, in the order of List, in
// batches of up to size, each enriched as List enriches a page. It reads the
// list once, without counting it or caching it: an export reads it whole.
func (s *Service[T]) Stream(ctx context.Context, filter export.GetIndicatorFilter, size int, yield func([]T) error) error {
	err := s.repository.Stream(ctx, filter, size, func(rows []T) error {
		if s.spec.Enrich != nil {
			var err error
			if rows, err = s.spec.Enrich(ctx, rows); err != nil {
				return fmt.Errorf("enrich: %w", err)
			}
		}
		return yield(rows)
	})
	if err != nil {
		return fmt.Errorf("%s: stream: %w", s.spec.Name, err)
	}
	return nil
}

// GetAvailableYears returns the years present in the indicator, newest first.
func (s *Service[T]) GetAvailableYears(ctx context.Context) ([]int32, error) {
	years, err := readThrough(ctx, s.cache, s.key(s.spec.Keys.Years, nil), s.repository.AvailableYears)
	if err != nil {
		return nil, fmt.Errorf("%s: available years: %w", s.spec.Name, err)
	}
	return years, nil
}

// GetAvailableFaktTradeMethods returns the trade methods present in the
// indicator.
func (s *Service[T]) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	methods, err := readThrough(ctx, s.cache, s.key(s.spec.Keys.TradeMethods, nil), s.repository.AvailableTradeMethods)
	if err != nil {
		return nil, fmt.Errorf("%s: available trade methods: %w", s.spec.Name, err)
	}
	return methods, nil
}

// GetLastUpdatedAt returns when the data served was published, or nil before
// the first publish. It is never cached.
func (s *Service[T]) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	lastUpdatedAt, err := s.repository.LastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: last updated: %w", s.spec.Name, err)
	}
	return lastUpdatedAt, nil
}

func (s *Service[T]) key(prefix string, params any) string {
	if prefix == "" {
		return ""
	}
	return cache.GenerateKey(prefix, params)
}

// readThrough returns the cached value of a key, or loads and caches it. An
// empty key reads without the cache.
func readThrough[V any](
	ctx context.Context,
	store *cache.Cache,
	key string,
	load func(context.Context) (V, error),
) (V, error) {
	if key == "" {
		return load(ctx)
	}
	var cached V
	if store.Get(ctx, key, &cached) {
		return cached, nil
	}
	value, err := load(ctx)
	if err != nil {
		return value, err
	}
	store.Set(ctx, key, value)
	return value, nil
}
