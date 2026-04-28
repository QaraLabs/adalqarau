package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) CompleteUnload(ctx context.Context, id int64, url string) error {
	return r.queries.CompleteUnload(ctx, db.CompleteUnloadParams{
		ID:     int32(id),
		Status: int32(export.UnloadStatusCompleted),
		Url:    url,
	})
}
