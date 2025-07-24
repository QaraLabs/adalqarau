package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (r *Repository) GetUnloadListByLogin(
	ctx context.Context,
	login string,
) ([]models.Unload, error) {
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

	var unloads []models.Unload
	for rows.Next() {
		var unload models.Unload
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
