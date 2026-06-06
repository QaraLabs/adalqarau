package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) UpdateUnloadStatus(ctx context.Context, id int64, status export.Status) error {
	const op = "repository.Repository.UpdateUnloadStatus"

	err := r.queries.UpdateUnloadStatus(ctx, db.UpdateUnloadStatusParams{
		ID:     int32(id),
		Status: int32(status),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
