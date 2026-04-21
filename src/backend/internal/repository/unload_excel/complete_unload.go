package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) CompleteUnload(ctx context.Context, id int64, url string) error {
	query := `
		UPDATE unload_requests
		SET status = $2, url = $3, updated_at = NOW()
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, id, export.UnloadStatusCompleted, url)
	return err
}
