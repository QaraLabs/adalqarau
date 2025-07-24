package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (r *Repository) CancelUnload(ctx context.Context, id int64) error {
	query := `
		UPDATE unload_requests
		SET status = $2, updated_at = NOW()
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, id, models.UnloadStatusCanceled)
	return err
}
