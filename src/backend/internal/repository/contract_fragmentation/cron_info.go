package contract_fragmentation

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
)

const entityTypeContractFragmentation = "contract_fragmentation"

func (r *Repository) GetLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	const op = "contract_fragmentation.Repository.GetLastProcessedID"

	lastID, err := r.queries.GetLastProcessedID(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("%s: get last processed id: %w", op, err)
	}
	if lastID == nil {
		return 0, nil
	}
	return *lastID, nil
}

func (r *Repository) UpdateLastProcessedID(ctx context.Context, entityType string, id int64) error {
	const op = "contract_fragmentation.Repository.UpdateLastProcessedID"

	err := r.queries.UpsertLastProcessedID(ctx, db.UpsertLastProcessedIDParams{
		EntityType:      entityType,
		LastProcessedID: &id,
	})
	if err != nil {
		return fmt.Errorf("%s: update last processed id: %w", op, err)
	}
	return nil
}

func (r *Repository) GetLastProcessedContractID(ctx context.Context) (int64, error) {
	const op = "contract_fragmentation.Repository.GetLastProcessedContractID"

	id, err := r.GetLastProcessedID(ctx, entityTypeContractFragmentation)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (r *Repository) UpdateLastProcessedContractID(ctx context.Context, id int64) error {
	const op = "contract_fragmentation.Repository.UpdateLastProcessedContractID"

	if err := r.UpdateLastProcessedID(ctx, entityTypeContractFragmentation, id); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) GetMaxContractID(ctx context.Context) (int64, error) {
	const op = "contract_fragmentation.Repository.GetMaxContractID"

	maxID, err := r.queries.GetMaxContractID(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: get max contract id: %w", op, err)
	}
	return maxID, nil
}
