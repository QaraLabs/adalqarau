package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) GetUnloadRequestByID(ctx context.Context, id int64) (export.Unload, error) {
	query := `
		SELECT id, priority, request, status, url, author, created_at, updated_at, indicator
		FROM unload_requests
		WHERE id = $1
		LIMIT 1`

	var unload export.Unload
	var requestJSON []byte

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&unload.ID,
		&unload.Priority,
		&requestJSON,
		&unload.Status,
		&unload.URL,
		&unload.Author,
		&unload.CreatedAt,
		&unload.UpdatedAt,
		&unload.Indicator,
	)
	if err != nil {
		return export.Unload{}, err
	}

	if err = unload.FromRequestJSONB(requestJSON); err != nil {
		return export.Unload{}, err
	}

	return unload, nil
}
