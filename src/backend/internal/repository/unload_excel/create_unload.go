package repository

import (
	"context"
	"fmt"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	const op = "repository.CreateUnload"
	query := `
		INSERT INTO unload_requests (request, status, url, author, created_at, updated_at, indicator)
		VALUES ($1::jsonb, $2, $3, $4, NOW(), NOW(), $5)
		RETURNING id`

	var id int64

	requestJSON, err := unload.ToRequestJSONB()
	if err != nil {
		return 0, fmt.Errorf("%s: convert to JSONB: %w", op, err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: begin transaction: %w", op, err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(
		ctx,
		query,
		requestJSON,
		unload.Status,
		unload.URL,
		unload.Author,
		unload.Indicator,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("%s: insert unload request: %w", op, err)
	}

	if _, err = tx.Exec(ctx, `SELECT pg_notify($1, $2)`, UnloadCreatedNotifyChannel, strconv.FormatInt(id, 10)); err != nil {
		return 0, fmt.Errorf("%s: notify unload request: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%s: commit transaction: %w", op, err)
	}

	return id, nil
}
