package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) CancelUnload(ctx context.Context, id int64) error {
	return r.queries.UpdateUnloadStatus(ctx, db.UpdateUnloadStatusParams{
		ID:     int32(id),
		Status: int32(export.UnloadStatusCanceled),
	})
}
