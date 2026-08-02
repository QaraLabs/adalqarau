package clickhousecontrol

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidGeneration  = errors.New("invalid ClickHouse generation")
	ErrGenerationConflict = errors.New("ClickHouse generation conflicts with existing metadata")
	ErrInvalidTransition  = errors.New("invalid ClickHouse generation transition")
)

const (
	BackendPostgres   = "postgres"
	BackendShadow     = "shadow"
	BackendClickHouse = "clickhouse"
)

type Route struct {
	Backend      string
	GenerationID string
}

type Queries interface {
	ActivateClickHouseGeneration(context.Context, db.ActivateClickHouseGenerationParams) (int64, error)
	CreateClickHouseGeneration(context.Context, db.CreateClickHouseGenerationParams) (string, error)
	GetClickHouseModuleRoute(context.Context, string) (db.GetClickHouseModuleRouteRow, error)
	MarkClickHouseGenerationFailed(context.Context, db.MarkClickHouseGenerationFailedParams) (int64, error)
	MarkClickHouseGenerationReady(context.Context, db.MarkClickHouseGenerationReadyParams) (int64, error)
	RollbackClickHouseModuleToPostgres(context.Context, string) error
	ShadowClickHouseGeneration(context.Context, db.ShadowClickHouseGenerationParams) (int64, error)
}

type Repository struct {
	queries Queries
}

func New(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) CreateGeneration(
	ctx context.Context,
	generationID string,
	module string,
	sourceManifestSHA256 string,
) error {
	id, err := parseGenerationID(generationID)
	if err != nil || strings.TrimSpace(module) == "" || !validSHA256(sourceManifestSHA256) {
		return ErrInvalidGeneration
	}

	_, err = r.queries.CreateClickHouseGeneration(ctx, db.CreateClickHouseGenerationParams{
		GenerationID:         id,
		Module:               module,
		SourceManifestSha256: sourceManifestSHA256,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrGenerationConflict
	}
	if err != nil {
		return fmt.Errorf("create ClickHouse generation: %w", err)
	}
	return nil
}

func (r *Repository) MarkReady(
	ctx context.Context,
	generationID string,
	manifestSHA256 string,
	manifest []byte,
	totalRows int64,
) error {
	id, err := parseGenerationID(generationID)
	if err != nil || !validSHA256(manifestSHA256) || !json.Valid(manifest) || totalRows < 0 {
		return ErrInvalidGeneration
	}

	rowsAffected, err := r.queries.MarkClickHouseGenerationReady(
		ctx,
		db.MarkClickHouseGenerationReadyParams{
			ManifestSha256: manifestSHA256,
			Manifest:       manifest,
			TotalRows:      totalRows,
			GenerationID:   id,
		},
	)
	if err != nil {
		return fmt.Errorf("mark ClickHouse generation ready: %w", err)
	}
	return requireTransition(rowsAffected)
}

func (r *Repository) MarkFailed(
	ctx context.Context,
	generationID string,
	generationErr error,
) error {
	id, err := parseGenerationID(generationID)
	if err != nil || generationErr == nil {
		return ErrInvalidGeneration
	}

	rowsAffected, err := r.queries.MarkClickHouseGenerationFailed(
		ctx,
		db.MarkClickHouseGenerationFailedParams{
			LastError:    generationErr.Error(),
			GenerationID: id,
		},
	)
	if err != nil {
		return fmt.Errorf("mark ClickHouse generation failed: %w", err)
	}
	return requireTransition(rowsAffected)
}

func (r *Repository) Activate(
	ctx context.Context,
	module string,
	generationID string,
) error {
	id, err := parseGenerationID(generationID)
	if err != nil || strings.TrimSpace(module) == "" {
		return ErrInvalidGeneration
	}

	rowsAffected, err := r.queries.ActivateClickHouseGeneration(
		ctx,
		db.ActivateClickHouseGenerationParams{Module: module, GenerationID: id},
	)
	if err != nil {
		return fmt.Errorf("activate ClickHouse generation: %w", err)
	}
	return requireTransition(rowsAffected)
}

func (r *Repository) Shadow(
	ctx context.Context,
	module string,
	generationID string,
) error {
	id, err := parseGenerationID(generationID)
	if err != nil || strings.TrimSpace(module) == "" {
		return ErrInvalidGeneration
	}

	rowsAffected, err := r.queries.ShadowClickHouseGeneration(
		ctx,
		db.ShadowClickHouseGenerationParams{Module: module, GenerationID: id},
	)
	if err != nil {
		return fmt.Errorf("shadow ClickHouse generation: %w", err)
	}
	return requireTransition(rowsAffected)
}

func (r *Repository) RollbackToPostgres(ctx context.Context, module string) error {
	if strings.TrimSpace(module) == "" {
		return ErrInvalidGeneration
	}
	if err := r.queries.RollbackClickHouseModuleToPostgres(ctx, module); err != nil {
		return fmt.Errorf("rollback ClickHouse module to PostgreSQL: %w", err)
	}
	return nil
}

func (r *Repository) GetRoute(ctx context.Context, module string) (string, string, error) {
	route, err := r.GetModuleRoute(ctx, module)
	return route.Backend, route.GenerationID, err
}

func (r *Repository) GetModuleRoute(ctx context.Context, module string) (Route, error) {
	row, err := r.queries.GetClickHouseModuleRoute(ctx, module)
	if errors.Is(err, pgx.ErrNoRows) {
		return Route{Backend: BackendPostgres}, nil
	}
	if err != nil {
		return Route{}, fmt.Errorf("get ClickHouse module route: %w", err)
	}
	if row.Backend == BackendPostgres {
		return Route{Backend: BackendPostgres}, nil
	}
	if _, err = uuid.Parse(row.GenerationID); err != nil {
		return Route{}, fmt.Errorf("get ClickHouse module route: %w", err)
	}
	return Route{Backend: row.Backend, GenerationID: row.GenerationID}, nil
}

func parseGenerationID(value string) (pgtype.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return pgtype.UUID{}, err
	}
	return pgtype.UUID{Bytes: id, Valid: true}, nil
}

func validSHA256(value string) bool {
	if len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil && value == strings.ToLower(value)
}

func requireTransition(rowsAffected int64) error {
	if rowsAffected != 1 {
		return ErrInvalidTransition
	}
	return nil
}
