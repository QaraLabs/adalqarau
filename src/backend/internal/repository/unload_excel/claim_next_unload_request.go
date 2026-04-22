package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) ClaimNextUnloadRequest(ctx context.Context) (export.Unload, error) {
	query := `
		WITH next_request AS (
			SELECT id
			FROM unload_requests
			WHERE status = $1
			ORDER BY created_at
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE unload_requests ur
		SET status = $2, updated_at = NOW()
		FROM next_request
		WHERE ur.id = next_request.id
		RETURNING ur.id, ur.request, ur.status, ur.url, ur.author, ur.created_at, ur.updated_at, ur.indicator`

	var unload export.Unload
	var requestJSON []byte

	err := r.pool.QueryRow(ctx, query, export.UnloadStatusCreated, export.UnloadStatusInProgress).Scan(
		&unload.ID,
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
