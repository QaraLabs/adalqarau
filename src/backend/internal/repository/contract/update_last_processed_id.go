package contract

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

func (r *Repository) UpdateLastProcessedID(
	ctx context.Context,
	entityType string,
	lastID int64,
) error {
	return r.queries.UpsertLastProcessedID(ctx, db.UpsertLastProcessedIDParams{
		EntityType:      entityType,
		LastProcessedID: &lastID,
	})
}
