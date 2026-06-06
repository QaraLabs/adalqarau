package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

func (r *Repository) UpdateLastProcessedID(
	ctx context.Context,
	entityType string,
	lastID int64,
) error {
	const op = "contract.Repository.UpdateLastProcessedID"

	err := r.queries.UpsertLastProcessedID(ctx, db.UpsertLastProcessedIDParams{
		EntityType:      entityType,
		LastProcessedID: &lastID,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
