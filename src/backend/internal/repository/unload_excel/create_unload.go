package repository

import (
	"context"
	"fmt"
	"strconv"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	const op = "repository.Repository.CreateUnload"

	requestJSON, err := unload.ToRequestJSONB()
	if err != nil {
		return 0, fmt.Errorf("%s: convert to JSONB: %w", op, err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: begin transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := r.queries.WithTx(tx)
	var id int64
	err = tx.QueryRow(
		ctx,
		`INSERT INTO unload_requests (request, status, url, author, created_at, updated_at, indicator)
VALUES ($1::jsonb, $2, $3, $4, NOW(), NOW(), $5)
RETURNING id::bigint`,
		string(requestJSON),
		int32(unload.Status),
		unload.URL,
		unload.Author,
		int32(unload.Indicator),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("%s: insert unload request: %w", op, err)
	}

	if err = queries.NotifyUnloadCreated(ctx, db.NotifyUnloadCreatedParams{
		PgNotify:   UnloadCreatedNotifyChannel,
		PgNotify_2: strconv.FormatInt(id, 10),
	}); err != nil {
		return 0, fmt.Errorf("%s: notify unload request: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%s: commit transaction: %w", op, err)
	}

	return id, nil
}
