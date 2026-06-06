package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) CancelUnload(ctx context.Context, id int64) error {
	const op = "repository.Repository.CancelUnload"

	err := r.queries.UpdateUnloadStatus(ctx, db.UpdateUnloadStatusParams{
		ID:     int32(id),
		Status: int32(export.UnloadStatusCanceled),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
