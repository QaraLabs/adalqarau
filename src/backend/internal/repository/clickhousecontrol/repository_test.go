package clickhousecontrol

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const testSHA256 = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestGenerationLifecycle(t *testing.T) {
	t.Parallel()
	queries := &queryStub{
		route: db.GetClickHouseModuleRouteRow{
			Backend: BackendClickHouse, GenerationID: uuid.NewString(),
		},
		rowsAffected: 1,
	}
	repository := New(queries)
	generationID := uuid.NewString()

	if err := repository.CreateGeneration(
		t.Context(), generationID, "market_stats", testSHA256,
	); err != nil {
		t.Fatal(err)
	}
	if err := repository.MarkReady(
		t.Context(), generationID, testSHA256, []byte(`{"partitions":[]}`), 0,
	); err != nil {
		t.Fatal(err)
	}
	if err := repository.Shadow(t.Context(), "market_stats", generationID); err != nil {
		t.Fatal(err)
	}
	if err := repository.Activate(t.Context(), "market_stats", generationID); err != nil {
		t.Fatal(err)
	}
	backend, activeGeneration, err := repository.GetRoute(t.Context(), "market_stats")
	if err != nil || backend != BackendClickHouse || activeGeneration != queries.route.GenerationID {
		t.Fatalf("route = (%q, %q, %v)", backend, activeGeneration, err)
	}
	if err = repository.RollbackToPostgres(t.Context(), "market_stats"); err != nil {
		t.Fatal(err)
	}
}

func TestGenerationRejectsInvalidInputAndTransitions(t *testing.T) {
	t.Parallel()
	repository := New(&queryStub{})
	generationID := uuid.NewString()

	if err := repository.CreateGeneration(
		t.Context(), generationID, "market_stats", "bad-hash",
	); !errors.Is(err, ErrInvalidGeneration) {
		t.Fatalf("invalid hash error = %v", err)
	}
	if err := repository.MarkReady(
		t.Context(), generationID, testSHA256, []byte(`not-json`), 1,
	); !errors.Is(err, ErrInvalidGeneration) {
		t.Fatalf("invalid manifest error = %v", err)
	}
	if err := repository.Activate(
		t.Context(), "market_stats", generationID,
	); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("invalid transition error = %v", err)
	}
}

func TestNoRouteUsesPostgres(t *testing.T) {
	t.Parallel()
	for _, queries := range []*queryStub{
		{getErr: pgx.ErrNoRows},
		{route: db.GetClickHouseModuleRouteRow{Backend: BackendPostgres}},
	} {
		repository := New(queries)
		backend, generationID, err := repository.GetRoute(t.Context(), "market_stats")
		if err != nil || backend != BackendPostgres || generationID != "" {
			t.Fatalf("route = (%q, %q, %v), want PostgreSQL", backend, generationID, err)
		}
	}
}

func TestCreateGenerationRejectsMetadataConflict(t *testing.T) {
	t.Parallel()
	repository := New(&queryStub{createErr: pgx.ErrNoRows})
	err := repository.CreateGeneration(
		t.Context(), uuid.NewString(), "market_stats", testSHA256,
	)
	if !errors.Is(err, ErrGenerationConflict) {
		t.Fatalf("conflict error = %v", err)
	}
}

type queryStub struct {
	route        db.GetClickHouseModuleRouteRow
	getErr       error
	createErr    error
	rowsAffected int64
}

func (s *queryStub) ActivateClickHouseGeneration(
	context.Context,
	db.ActivateClickHouseGenerationParams,
) (int64, error) {
	return s.rowsAffected, nil
}

func (s *queryStub) CreateClickHouseGeneration(
	context.Context,
	db.CreateClickHouseGenerationParams,
) (string, error) {
	return s.route.GenerationID, s.createErr
}

func (s *queryStub) GetClickHouseModuleRoute(
	context.Context,
	string,
) (db.GetClickHouseModuleRouteRow, error) {
	return s.route, s.getErr
}

func (s *queryStub) MarkClickHouseGenerationFailed(
	context.Context,
	db.MarkClickHouseGenerationFailedParams,
) (int64, error) {
	return s.rowsAffected, nil
}

func (s *queryStub) MarkClickHouseGenerationReady(
	context.Context,
	db.MarkClickHouseGenerationReadyParams,
) (int64, error) {
	return s.rowsAffected, nil
}

func (s *queryStub) RollbackClickHouseModuleToPostgres(context.Context, string) error {
	return nil
}

func (s *queryStub) ShadowClickHouseGeneration(
	context.Context,
	db.ShadowClickHouseGenerationParams,
) (int64, error) {
	return s.rowsAffected, nil
}
