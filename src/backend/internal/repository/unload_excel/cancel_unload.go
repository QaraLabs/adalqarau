package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) CancelUnload(ctx context.Context, id int64) error {
	query := `
		UPDATE unload_requests
		SET status = $2, updated_at = NOW()
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, id, export.UnloadStatusCanceled)
	return err
}
