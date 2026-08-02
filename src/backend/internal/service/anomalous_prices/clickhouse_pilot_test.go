package anomalousprices

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type pilotRepositoryStub struct {
	Repository
	items []AnomalousPrice
	total int
	err   error
}

func (s pilotRepositoryStub) List(context.Context, GetParams) ([]AnomalousPrice, int, error) {
	return s.items, s.total, s.err
}

type readRouteStub struct {
	backend      string
	generationID string
	err          error
}

func (s readRouteStub) GetRoute(context.Context, string) (string, string, error) {
	return s.backend, s.generationID, s.err
}

type generationRepositoryStub struct {
	items []AnomalousPrice
	total int
	err   error
}

func (s generationRepositoryStub) ListGeneration(
	context.Context,
	string,
	GetParams,
) ([]AnomalousPrice, int, error) {
	return s.items, s.total, s.err
}

func TestClickHousePilotUsesPinnedGeneration(t *testing.T) {
	postgresItems := []AnomalousPrice{{ID: 1}}
	clickHouseItems := []AnomalousPrice{{ID: 2}}
	service := NewService(pilotRepositoryStub{items: postgresItems, total: 1}, nil, nil, nil).
		WithClickHousePilot(
			readRouteStub{backend: "clickhouse", generationID: "generation-1"},
			generationRepositoryStub{items: clickHouseItems, total: 2},
		)

	items, total, err := service.list(context.Background(), GetParams{})
	require.NoError(t, err)
	require.Equal(t, clickHouseItems, items)
	require.Equal(t, 2, total)
}

func TestClickHousePilotFallsBackToPostgres(t *testing.T) {
	postgresItems := []AnomalousPrice{{ID: 1}}
	service := NewService(pilotRepositoryStub{items: postgresItems, total: 1}, nil, nil, nil).
		WithClickHousePilot(
			readRouteStub{backend: "clickhouse", generationID: "generation-1"},
			generationRepositoryStub{err: errors.New("clickhouse unavailable")},
		)

	items, total, err := service.list(context.Background(), GetParams{})
	require.NoError(t, err)
	require.Equal(t, postgresItems, items)
	require.Equal(t, 1, total)
}

func TestClickHouseShadowAlwaysServesPostgres(t *testing.T) {
	postgresItems := []AnomalousPrice{{ID: 1}}
	service := NewService(pilotRepositoryStub{items: postgresItems, total: 1}, nil, nil, nil).
		WithClickHousePilot(
			readRouteStub{backend: "shadow", generationID: "generation-1"},
			generationRepositoryStub{items: []AnomalousPrice{{ID: 2}}, total: 2},
		)

	items, total, err := service.list(context.Background(), GetParams{})
	require.NoError(t, err)
	require.Equal(t, postgresItems, items)
	require.Equal(t, 1, total)
}

func TestClickHousePilotRejectsUnknownRoute(t *testing.T) {
	postgresItems := []AnomalousPrice{{ID: 1}}
	service := NewService(pilotRepositoryStub{items: postgresItems, total: 1}, nil, nil, nil).
		WithClickHousePilot(
			readRouteStub{backend: "unknown", generationID: "generation-1"},
			generationRepositoryStub{items: []AnomalousPrice{{ID: 2}}, total: 2},
		)

	items, total, err := service.list(context.Background(), GetParams{})
	require.NoError(t, err)
	require.Equal(t, postgresItems, items)
	require.Equal(t, 1, total)
}
