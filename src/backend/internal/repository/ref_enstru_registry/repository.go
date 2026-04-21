package ref_enstru_registry

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/ref_enstru_registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	pool database.DBPool
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}

// Insert adds a new ENSTRU code to the registry.
// Returns error if the code already exists (violates unique constraint).
func (r *Repository) Insert(
	ctx context.Context,
	enstruCode string,
) (*ref_enstru_registry.RefEnstruRegistry, error) {
	query := `
		INSERT INTO ref_enstru_registry (ref_enstru_code, created_at, updated_at)
		VALUES ($1, NOW(), NOW())
		RETURNING id, ref_enstru_code, created_at, updated_at
	`

	var registry ref_enstru_registry.RefEnstruRegistry
	err := r.pool.QueryRow(ctx, query, enstruCode).Scan(
		&registry.ID,
		&registry.RefEnstruCode,
		&registry.CreatedAt,
		&registry.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert enstru code: %w", err)
	}

	return &registry, nil
}

// Exists checks if an ENSTRU code already exists in the registry.
func (r *Repository) Exists(ctx context.Context, enstruCode string) (bool, error) {
	query, args, err := sq.Select("1").
		From("ref_enstru_registry").
		Where(sq.Eq{"ref_enstru_code": enstruCode}).
		Limit(1).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false, fmt.Errorf("build query: %w", err)
	}

	var exists int
	err = r.pool.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("check existence: %w", err)
	}

	return true, nil
}

// GetBatch retrieves a batch of ENSTRU codes using keyset pagination.
// Returns codes with ID > lastID, ordered by ID ascending.
func (r *Repository) GetBatch(
	ctx context.Context,
	lastID int64,
	limit int,
) ([]ref_enstru_registry.RefEnstruRegistry, error) {
	query, args, err := sq.Select("id", "ref_enstru_code", "created_at", "updated_at").
		From("ref_enstru_registry").
		Where(sq.Gt{"id": lastID}).
		OrderBy("id ASC").
		Limit(uint64(limit)).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query batch: %w", err)
	}
	defer rows.Close()

	var results []ref_enstru_registry.RefEnstruRegistry
	for rows.Next() {
		var item ref_enstru_registry.RefEnstruRegistry
		if scanErr := rows.Scan(&item.ID, &item.RefEnstruCode, &item.CreatedAt, &item.UpdatedAt); scanErr != nil {
			return nil, fmt.Errorf("scan row: %w", scanErr)
		}
		results = append(results, item)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("rows error: %w", rowsErr)
	}

	return results, nil
}
