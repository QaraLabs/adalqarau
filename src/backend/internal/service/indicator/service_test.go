package indicator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

type memoryStore map[string]string

func (s memoryStore) Get(_ context.Context, key string) (string, error) { return s[key], nil }

func (s memoryStore) Set(_ context.Context, key string, value any, _ time.Duration) error {
	text, ok := value.(string)
	if !ok {
		return fmt.Errorf("expected string cache payload, got %T", value)
	}
	s[key] = text
	return nil
}

func (s memoryStore) DeletePattern(context.Context, string) error { return nil }

// fakeRepository counts its reads and fails the one it is told to.
type fakeRepository[T any] struct {
	rows      []T
	total     int64
	years     []int32
	methods   []string
	updatedAt *time.Time
	failOn    string
	err       error
	calls     map[string]int
}

func (r *fakeRepository[T]) read(name string) error {
	if r.calls == nil {
		r.calls = map[string]int{}
	}
	r.calls[name]++
	if r.failOn == name {
		return r.err
	}
	return nil
}

func (r *fakeRepository[T]) List(context.Context, export.GetIndicatorFilter) ([]T, error) {
	if err := r.read("list"); err != nil {
		return nil, err
	}
	return append([]T(nil), r.rows...), nil
}

func (r *fakeRepository[T]) Stream(_ context.Context, _ export.GetIndicatorFilter, size int, yield func([]T) error) error {
	if err := r.read("stream"); err != nil {
		return err
	}
	for start := 0; start < len(r.rows); start += size {
		if err := yield(append([]T(nil), r.rows[start:min(start+size, len(r.rows))]...)); err != nil {
			return err
		}
	}
	return nil
}

func (r *fakeRepository[T]) Count(context.Context, export.GetIndicatorFilter) (int64, error) {
	return r.total, r.read("count")
}

func (r *fakeRepository[T]) AvailableYears(context.Context) ([]int32, error) {
	return r.years, r.read("years")
}

func (r *fakeRepository[T]) AvailableTradeMethods(context.Context) ([]string, error) {
	return r.methods, r.read("methods")
}

func (r *fakeRepository[T]) LastUpdatedAt(context.Context) (*time.Time, error) {
	return r.updatedAt, r.read("updated")
}

func TestStreamEnrichesEachBatchWithoutCountingOrCaching(t *testing.T) {
	t.Parallel()
	repository := &fakeRepository[int]{rows: []int{1, 2, 3, 4, 5}, total: 5}
	enrichedBatches := 0
	service := New[int](repository, cache.New(slog.New(slog.DiscardHandler), memoryStore{}), Spec[int]{
		Name: "test",
		Keys: testKeys,
		Enrich: func(_ context.Context, rows []int) ([]int, error) {
			enrichedBatches++
			for position := range rows {
				rows[position] *= 10
			}
			return rows, nil
		},
	})

	var got [][]int
	err := service.Stream(t.Context(), export.GetIndicatorFilter{}, 2, func(rows []int) error {
		got = append(got, rows)
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, [][]int{{10, 20}, {30, 40}, {50}}, got)
	assert.Equal(t, 3, enrichedBatches)
	assert.Equal(t, map[string]int{"stream": 1}, repository.calls, "one read, no count")
}

var testKeys = Keys{List: "test:get", Years: "test:years", TradeMethods: "test:methods"}

func TestListCachesTheEnrichedPage(t *testing.T) {
	t.Parallel()
	repository := &fakeRepository[int]{rows: []int{1, 2}, total: 7}
	enriched := 0
	service := New[int](repository, cache.New(slog.New(slog.DiscardHandler), memoryStore{}), Spec[int]{
		Name: "test", Keys: testKeys,
		Enrich: func(_ context.Context, rows []int) ([]int, error) {
			enriched++
			for position := range rows {
				rows[position] *= 100
			}
			return rows, nil
		},
	})

	for range 2 {
		rows, total, err := service.List(t.Context(), export.GetIndicatorFilter{Page: 1})
		require.NoError(t, err)
		assert.Equal(t, []int{100, 200}, rows, "a cached page is not enriched twice")
		assert.Equal(t, int64(7), total)
	}

	assert.Equal(t, 1, repository.calls["list"])
	assert.Equal(t, 1, repository.calls["count"])
	assert.Equal(t, 1, enriched)

	_, _, err := service.List(t.Context(), export.GetIndicatorFilter{Page: 2})
	require.NoError(t, err)
	assert.Equal(t, 2, repository.calls["list"], "another filter is another entry")
}

func TestReadsWithoutAKeyOrCacheReadThrough(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		store *cache.Cache
		keys  Keys
	}{
		{name: "no keys", store: cache.New(slog.New(slog.DiscardHandler), memoryStore{})},
		{name: "no cache", keys: testKeys},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			repository := &fakeRepository[int]{rows: []int{1}, total: 1, years: []int32{2025}, methods: []string{"a"}}
			service := New[int](repository, test.store, Spec[int]{Name: "test", Keys: test.keys})

			for range 2 {
				rows, total, err := service.List(t.Context(), export.GetIndicatorFilter{})
				require.NoError(t, err)
				assert.Equal(t, []int{1}, rows)
				assert.Equal(t, int64(1), total)
				years, err := service.GetAvailableYears(t.Context())
				require.NoError(t, err)
				assert.Equal(t, []int32{2025}, years)
				methods, err := service.GetAvailableFaktTradeMethods(t.Context())
				require.NoError(t, err)
				assert.Equal(t, []string{"a"}, methods)
			}

			assert.Equal(t, map[string]int{"list": 2, "count": 2, "years": 2, "methods": 2}, repository.calls)
		})
	}
}

func TestFilterValuesAreCachedAndFreshnessIsNot(t *testing.T) {
	t.Parallel()
	updatedAt := time.Date(2026, 10, 13, 18, 30, 0, 0, time.UTC)
	repository := &fakeRepository[int]{years: []int32{2025}, methods: []string{"a"}, updatedAt: &updatedAt}
	service := New[int](repository, cache.New(slog.New(slog.DiscardHandler), memoryStore{}), Spec[int]{Name: "test", Keys: testKeys})

	for range 2 {
		years, err := service.GetAvailableYears(t.Context())
		require.NoError(t, err)
		assert.Equal(t, []int32{2025}, years)
		methods, err := service.GetAvailableFaktTradeMethods(t.Context())
		require.NoError(t, err)
		assert.Equal(t, []string{"a"}, methods)
		at, err := service.GetLastUpdatedAt(t.Context())
		require.NoError(t, err)
		assert.Equal(t, &updatedAt, at)
	}

	assert.Equal(t, map[string]int{"years": 1, "methods": 1, "updated": 2}, repository.calls)
}

func TestErrorsNameTheIndicatorAndKeepTheirCause(t *testing.T) {
	t.Parallel()
	cause := errors.New("read failed")
	call := func(service *Service[int]) map[string]func(context.Context) error {
		return map[string]func(context.Context) error{
			"list": func(ctx context.Context) error {
				_, _, err := service.List(ctx, export.GetIndicatorFilter{})
				return err
			},
			"count": func(ctx context.Context) error {
				_, _, err := service.List(ctx, export.GetIndicatorFilter{})
				return err
			},
			"years":   func(ctx context.Context) error { _, err := service.GetAvailableYears(ctx); return err },
			"methods": func(ctx context.Context) error { _, err := service.GetAvailableFaktTradeMethods(ctx); return err },
			"updated": func(ctx context.Context) error { _, err := service.GetLastUpdatedAt(ctx); return err },
		}
	}
	for _, failOn := range []string{"list", "count", "years", "methods", "updated"} {
		t.Run(failOn, func(t *testing.T) {
			t.Parallel()
			store := memoryStore{}
			repository := &fakeRepository[int]{failOn: failOn, err: cause}
			service := New[int](repository, cache.New(slog.New(slog.DiscardHandler), store), Spec[int]{Name: "test", Keys: testKeys})

			err := call(service)[failOn](t.Context())

			require.ErrorIs(t, err, cause)
			assert.True(t, strings.HasPrefix(err.Error(), "test: "), err.Error())
			assert.Empty(t, store, "a failed read caches nothing")
		})
	}
}

func TestEnrichFailureFailsTheListAndCachesNothing(t *testing.T) {
	t.Parallel()
	cause := errors.New("enrich failed")
	store := memoryStore{}
	repository := &fakeRepository[int]{rows: []int{1}}
	service := New[int](repository, cache.New(slog.New(slog.DiscardHandler), store), Spec[int]{
		Name: "test", Keys: testKeys,
		Enrich: func(context.Context, []int) ([]int, error) { return nil, cause },
	})

	rows, total, err := service.List(t.Context(), export.GetIndicatorFilter{})

	require.ErrorIs(t, err, cause)
	assert.Contains(t, err.Error(), "test: enrich: ")
	assert.Nil(t, rows)
	assert.Zero(t, total)
	assert.Empty(t, store)
}

// Every key a declared indicator uses, by indicator.
var declaredKeys = map[string]Keys{
	"minimal_dumping":       MinimalDumpingKeys,
	"super_dumping":         SuperDumpingKeys,
	"accelerated_payments":  AcceleratedPaymentsKeys,
	"contract_sum_increase": ContractSumIncreaseKeys,
	"partnership_intensity": PartnershipIntensityKeys,
	"joint_bidders":         JointBiddersKeys,
}

func TestDeclaredKeysAreOwnedAndInvalidated(t *testing.T) {
	t.Parallel()
	assert.ElementsMatch(t, cache.IndicatorNamespaces, keysOf(declaredKeys),
		"every indicator with cached reads is invalidated when a build is published")

	seen := map[string]string{}
	for namespace, keys := range declaredKeys {
		for _, key := range []string{keys.List, keys.Years, keys.TradeMethods} {
			if key == "" {
				continue
			}
			assert.True(t, strings.HasPrefix(key, namespace+":"), "%s is outside %s", key, namespace)
			assert.Empty(t, seen[key], "%s is shared", key)
			seen[key] = namespace
		}
	}
}

func keysOf(keys map[string]Keys) []string {
	names := make([]string, 0, len(keys))
	for name := range keys {
		names = append(names, name)
	}
	return names
}

// Entries written before the one list path name their rows per indicator. Under
// the same key they would decode as no rows with a non-zero count.
func TestListDoesNotReadEntriesOfTheOlderShape(t *testing.T) {
	t.Parallel()
	older := func(field string) string {
		payload, err := json.Marshal(map[string]any{field: []map[string]int{{"id": 1}}, "Count": 9})
		require.NoError(t, err)
		return string(payload)
	}
	tests := []struct {
		name  string
		key   string
		field string
		list  func(*testing.T, cache.Store) (int, int64)
	}{
		{"minimal dumping", "minimal_dumping:get", "Contracts", func(t *testing.T, store cache.Store) (int, int64) {
			return listed(t, NewMinimalDumping(&fakeRepository[analysis.MinimalDumpingContract]{rows: make([]analysis.MinimalDumpingContract, 2), total: 2}, companies{}, cache.New(slog.New(slog.DiscardHandler), store)))
		}},
		{"super dumping", "super_dumping:get", "Contracts", func(t *testing.T, store cache.Store) (int, int64) {
			return listed(t, NewSuperDumping(&fakeRepository[analysis.DumpingContract]{rows: make([]analysis.DumpingContract, 2), total: 2}, companies{}, cache.New(slog.New(slog.DiscardHandler), store)))
		}},
		{"accelerated payments", "accelerated_payments:get", "Contracts", func(t *testing.T, store cache.Store) (int, int64) {
			return listed(t, NewAcceleratedPayments(&fakeRepository[analysis.ProblematicContract]{rows: make([]analysis.ProblematicContract, 2), total: 2}, companies{}, cache.New(slog.New(slog.DiscardHandler), store)))
		}},
		{"contract sum increase", "contract_sum_increase:get_diffs", "Diffs", func(t *testing.T, store cache.Store) (int, int64) {
			return listed(t, NewContractSumIncrease(chainRepository{fakeRepository: &fakeRepository[analysis.ContractDiff]{rows: make([]analysis.ContractDiff, 2), total: 2}}, companies{}, cache.New(slog.New(slog.DiscardHandler), store)).Service)
		}},
		{"partnership intensity", "partnership_intensity:get", "Pairs", func(t *testing.T, store cache.Store) (int, int64) {
			return listed(t, NewPartnershipIntensity(partnershipIntensityRepository{fakeRepository: &fakeRepository[analysis.CustomerSupplierPair]{rows: make([]analysis.CustomerSupplierPair, 2), total: 2}}, companies{}, cache.New(slog.New(slog.DiscardHandler), store)).Service)
		}},
		{"joint bidders", "joint_bidders:get:v2", "Cobidders", func(t *testing.T, store cache.Store) (int, int64) {
			return listed(t, NewJointBidders(&fakeRepository[analysis.FrequentCobidder]{rows: make([]analysis.FrequentCobidder, 2), total: 2}, nil, companies{}, cache.New(slog.New(slog.DiscardHandler), store)).Service)
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			store := memoryStore{cache.GenerateKey(test.key, export.GetIndicatorFilter{}): older(test.field)}

			rows, total := test.list(t, store)

			assert.Equal(t, 2, rows)
			assert.Equal(t, int64(2), total)
		})
	}
}

func listed[T any](t *testing.T, service *Service[T]) (int, int64) {
	t.Helper()
	rows, total, err := service.List(t.Context(), export.GetIndicatorFilter{})
	require.NoError(t, err)
	return len(rows), total
}

// companies is a registry of the given BINs.
type companies map[string]*company.Company

func (c companies) GetCompanyByBIN(_ context.Context, bin string) (*company.Company, error) {
	return c[bin], nil
}

func (c companies) GetCompaniesByBINs(_ context.Context, bins []string) (map[string]*company.Company, error) {
	found := map[string]*company.Company{}
	for _, bin := range bins {
		if registered, ok := c[bin]; ok {
			found[bin] = registered
		}
	}
	return found, nil
}

type chainRepository struct {
	*fakeRepository[analysis.ContractDiff]
	diff      *analysis.ContractDiff
	contracts []contract.Contract
	err       error
}

func (r chainRepository) GetByRootID(context.Context, int64) (*analysis.ContractDiff, error) {
	return r.diff, r.err
}

func (r chainRepository) ContractsByRootID(context.Context, int64) ([]contract.Contract, error) {
	return r.contracts, nil
}

type partnershipIntensityRepository struct {
	*fakeRepository[analysis.CustomerSupplierPair]
}

func (partnershipIntensityRepository) GetPartnershipContracts(context.Context, string, string, int32, []int32, int32, int32) ([]contract.Contract, int64, error) {
	return nil, 0, nil
}
