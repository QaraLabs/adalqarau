package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) GetUnloadListByLogin(
	ctx context.Context,
	login string,
) ([]export.Unload, error) {
	query := `
		SELECT id, priority, request, status, url, author, created_at, updated_at, indicator
		FROM unload_requests
		WHERE author = $1
		ORDER BY id DESC`

	rows, err := r.pool.Query(ctx, query, login)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var unloads []export.Unload
	for rows.Next() {
		var unload export.Unload
		var requestJSON []byte

		err = rows.Scan(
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
			return nil, err
		}

		err = unload.FromRequestJSONB(requestJSON)
		if err != nil {
			return nil, err
		}

		unloads = append(unloads, unload)
	}

	return unloads, nil
}
