package refenstruregistry

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	ref_enstru_registry "github.com/QaraLabs/adalqarau/src/backend/internal/model/ref_enstru_registry"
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
	const op = "ref_enstru_registry.Repository.Insert"

	row, err := r.queries.CreateRefEnstruRegistry(ctx, enstruCode)
	if err != nil {
		return nil, fmt.Errorf("%s: insert enstru code: %w", op, err)
	}

	return &ref_enstru_registry.RefEnstruRegistry{
		ID:            row.ID,
		RefEnstruCode: row.RefEnstruCode,
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}, nil
}

func (r *Repository) Exists(ctx context.Context, enstruCode string) (bool, error) {
	const op = "ref_enstru_registry.Repository.Exists"

	exists, err := r.queries.RefEnstruRegistryExists(ctx, enstruCode)
	if err != nil {
		return false, fmt.Errorf("%s: check existence: %w", op, err)
	}

	return exists, nil
}

func (r *Repository) GetBatch(
	ctx context.Context,
	lastID int64,
	limit int,
) ([]ref_enstru_registry.RefEnstruRegistry, error) {
	const op = "ref_enstru_registry.Repository.GetBatch"

	rows, err := r.queries.ListRefEnstruRegistryBatch(ctx, db.ListRefEnstruRegistryBatchParams{
		ID:    lastID,
		Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("%s: query batch: %w", op, err)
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
