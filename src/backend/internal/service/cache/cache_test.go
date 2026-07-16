package cache

import (
	"context"
	"testing"
	"time"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
)

func TestProtectedIndicatorInvalidationPatternsIncludeLocalNamespaceAndSharedViews(t *testing.T) {
	t.Parallel()

	for _, indicator := range []string{
		"seasonal_year_end_spike",
		"duplicate_plan_costs",
		"unit_quantity_anomalies",
	} {
		assert.Equal(t, []string{
			KeyPrefix + indicator + ":*",
			KeyPrefix + "visualization:*",
			KeyPrefix + "home:*",
		}, indicatorInvalidationPatterns(indicator))
	}
}

func TestE2ERequestsBypassPersistentCache(t *testing.T) {
	store := &storeStub{value: `{"source":"ordinary-cache"}`}
	cache := New(store)
	ctx := context_info.SetE2EProvenance(
		t.Context(),
		42,
		"5d1c2c86-8529-44f7-8213-209059756f84",
	)
	var destination map[string]string

	found, err := cache.Get(ctx, "daca:test:key", &destination)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if found || store.getCalls != 0 {
		t.Fatalf("E2E Get() touched cache: found=%v calls=%d", found, store.getCalls)
	}
	if err = cache.Set(ctx, "daca:test:key", map[string]string{"source": "e2e"}); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	if store.setCalls != 0 {
		t.Fatalf("E2E Set() calls = %d, want 0", store.setCalls)
	}
	if err = cache.Invalidate(ctx, "daca:test:*"); err != nil {
		t.Fatalf("Invalidate() error = %v", err)
	}
	cache.InvalidateIndicator(ctx, "seasonal_year_end_spike")
	if store.deleteCalls != 0 {
		t.Fatalf("E2E cache invalidation calls = %d, want 0", store.deleteCalls)
	}

	found, err = cache.Get(t.Context(), "daca:test:key", &destination)
	if err != nil || !found {
		t.Fatalf("ordinary Get() = %v, %v", found, err)
	}
	if destination["source"] != "ordinary-cache" {
		t.Fatalf("ordinary cache value = %q", destination["source"])
	}
}

type storeStub struct {
	value       string
	getCalls    int
	setCalls    int
	deleteCalls int
}

func (s *storeStub) Get(context.Context, string) (string, error) {
	s.getCalls++
	return s.value, nil
}

func (s *storeStub) Set(context.Context, string, interface{}, time.Duration) error {
	s.setCalls++
	return nil
}

func (s *storeStub) DeletePattern(context.Context, string) error {
	s.deleteCalls++
	return nil
}
