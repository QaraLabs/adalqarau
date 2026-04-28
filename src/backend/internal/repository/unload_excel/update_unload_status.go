package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) UpdateUnloadStatus(ctx context.Context, id int64, status export.Status) error {
	return r.queries.UpdateUnloadStatus(ctx, db.UpdateUnloadStatusParams{
		ID:     int32(id),
		Status: int32(status),
	})
}
