package jointbidders

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	"github.com/stretchr/testify/require"
)

type jointCacheStore map[string]string

func (s jointCacheStore) Get(_ context.Context, key string) (string, error) { return s[key], nil }
func (s jointCacheStore) Set(_ context.Context, key string, value any, _ time.Duration) error {
	text, ok := value.(string)
	if !ok {
		return fmt.Errorf("expected string cache payload, got %T", value)
	}
	s[key] = text
	return nil
}
func (s jointCacheStore) DeletePattern(context.Context, string) error { return nil }

type jointCacheRepository struct {
	Repository
	month int32
	calls int
}

func (r *jointCacheRepository) List(context.Context, export.GetIndicatorFilter) ([]analysis.FrequentCobidder, int64, error) {
	r.calls++
	return []analysis.FrequentCobidder{{ID: 1, Year: 2024, Month: r.month}}, 1, nil
}

func TestJointCacheDoesNotReuseRowsWithoutMonth(t *testing.T) {
	for _, month := range []int32{0, 6} {
		filter := export.GetIndicatorFilter{}
		store := jointCacheStore{cache.GenerateKey("joint_bidders:get", filter): `{"Cobidders":[{"id":1,"year":2024}],"Count":1}`}
		repository := &jointCacheRepository{month: month}
		service := NewService(repository, nil, nil, cache.New(store))
		for range 2 {
			rows, count, err := service.GetFrequentCobidders(t.Context(), filter)
			require.NoError(t, err)
			require.Equal(t, 1, count)
			require.Len(t, rows, 1)
			require.Equal(t, month, rows[0].Month)
		}
		require.Equal(t, 1, repository.calls)
	}
}
