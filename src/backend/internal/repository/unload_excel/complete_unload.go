package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) CompleteUnload(ctx context.Context, id int64, url string) error {
	const op = "repository.Repository.CompleteUnload"

	err := r.queries.CompleteUnload(ctx, db.CompleteUnloadParams{
		ID:     int32(id),
		Status: int32(export.UnloadStatusCompleted),
		Url:    url,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
