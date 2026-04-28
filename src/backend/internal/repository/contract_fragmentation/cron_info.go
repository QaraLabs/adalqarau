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
	lastID, err := r.queries.GetLastProcessedID(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("get last processed id: %w", err)
	}
	if lastID == nil {
		return 0, nil
	}
	return *lastID, nil
}

func (r *Repository) UpdateLastProcessedID(ctx context.Context, entityType string, id int64) error {
	err := r.queries.UpsertLastProcessedID(ctx, db.UpsertLastProcessedIDParams{
		EntityType:      entityType,
		LastProcessedID: &id,
	})
	if err != nil {
		return fmt.Errorf("update last processed id: %w", err)
	}
	return nil
}

func (r *Repository) GetLastProcessedContractID(ctx context.Context) (int64, error) {
	return r.GetLastProcessedID(ctx, entityTypeContractFragmentation)
}

func (r *Repository) UpdateLastProcessedContractID(ctx context.Context, id int64) error {
	return r.UpdateLastProcessedID(ctx, entityTypeContractFragmentation, id)
}

func (r *Repository) GetMaxContractID(ctx context.Context) (int64, error) {
	maxID, err := r.queries.GetMaxContractID(ctx)
	if err != nil {
		return 0, fmt.Errorf("get max contract id: %w", err)
	}
	return maxID, nil
}
