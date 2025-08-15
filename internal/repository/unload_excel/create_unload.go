package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/export"
)

func (r *Repository) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	query := `
		INSERT INTO unload_requests (priority, request, status, url, author, created_at, updated_at, indicator)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW(), $6)
		RETURNING id`

	var id int64

	requestJSON, err := unload.ToRequestJSONB()
	if err != nil {
		return 0, err
	}

	err = r.pool.QueryRow(
		ctx,
		query,
		unload.Priority,
		requestJSON,
		unload.Status,
		unload.URL,
		unload.Author,
		unload.Indicator,
	).Scan(&id)

	return id, err
}
