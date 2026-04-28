package ref_enstru_registry

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/ref_enstru_registry"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}

func (r *Repository) Insert(
	ctx context.Context,
	enstruCode string,
) (*ref_enstru_registry.RefEnstruRegistry, error) {
	row, err := r.queries.CreateRefEnstruRegistry(ctx, enstruCode)
	if err != nil {
		return nil, fmt.Errorf("insert enstru code: %w", err)
	}

	return &ref_enstru_registry.RefEnstruRegistry{
		ID:            row.ID,
		RefEnstruCode: row.RefEnstruCode,
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}, nil
}

func (r *Repository) Exists(ctx context.Context, enstruCode string) (bool, error) {
	exists, err := r.queries.RefEnstruRegistryExists(ctx, enstruCode)
	if err != nil {
		return false, fmt.Errorf("check existence: %w", err)
	}

	return exists, nil
}

func (r *Repository) GetBatch(
	ctx context.Context,
	lastID int64,
	limit int,
) ([]ref_enstru_registry.RefEnstruRegistry, error) {
	rows, err := r.queries.ListRefEnstruRegistryBatch(ctx, db.ListRefEnstruRegistryBatchParams{
		ID:    lastID,
		Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("query batch: %w", err)
	}

	results := make([]ref_enstru_registry.RefEnstruRegistry, 0, len(rows))
	for _, row := range rows {
		results = append(results, ref_enstru_registry.RefEnstruRegistry{
			ID:            row.ID,
			RefEnstruCode: row.RefEnstruCode,
			CreatedAt:     row.CreatedAt.Time,
			UpdatedAt:     row.UpdatedAt.Time,
		})
	}

	return results, nil
}
