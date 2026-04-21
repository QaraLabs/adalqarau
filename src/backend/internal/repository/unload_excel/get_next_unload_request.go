package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) GetNextUnloadRequest(ctx context.Context) (export.Unload, error) {
	query := `
		SELECT id, priority, request, status, url, author, created_at, updated_at, indicator
		FROM unload_requests
		WHERE status = $1
		ORDER BY priority DESC, created_at
		FOR UPDATE SKIP LOCKED
		LIMIT 1`

	var unload export.Unload
	var requestJSON []byte

	err := r.pool.QueryRow(ctx, query, export.UnloadStatusCreated).Scan(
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

	err = unload.FromRequestJSONB(requestJSON)
	if err != nil {
		return export.Unload{}, err
	}

	return unload, nil
}
