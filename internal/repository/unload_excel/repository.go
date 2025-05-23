package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewUnloadExcelRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreateUnload(ctx context.Context, unload models.Unload) (int64, error) {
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

func (r *Repository) GetUnloadList(ctx context.Context) ([]models.Unload, error) {
	query := `
		SELECT id, priority, request, status, url, author, created_at, updated_at, indicator
		FROM unload_requests
		ORDER BY updated_at DESC`

	rows, err := r.pool.Query(ctx, query)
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

func (r *Repository) GetUnloadListByLogin(
	ctx context.Context,
	login string,
) ([]models.Unload, error) {
	query := `
		SELECT id, priority, request, status, url, author, created_at, updated_at, indicator
		FROM unload_requests
		WHERE author = $1
		ORDER BY updated_at DESC`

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

func (r *Repository) CancelUnload(ctx context.Context, id int64) error {
	query := `
		UPDATE unload_requests
		SET status = $2, updated_at = NOW()
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, id, models.UnloadStatusCanceled)
	return err
}

func (r *Repository) GetDownloadURL(ctx context.Context, id int64) (string, error) {
	query := `
		SELECT url
		FROM unload_requests
		WHERE id = $1`

	var url string
	err := r.pool.QueryRow(ctx, query, id).Scan(&url)
	return url, err
}

func (r *Repository) GetNextUnloadRequest(ctx context.Context) (models.Unload, error) {
	query := `
		SELECT id, priority, request, status, url, author, created_at, updated_at, indicator
		FROM unload_requests
		WHERE status = $1
		ORDER BY priority DESC, created_at
		LIMIT 1
		FOR UPDATE`

	var unload models.Unload
	var requestJSON []byte

	err := r.pool.QueryRow(ctx, query, models.UnloadStatusCreated).Scan(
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
		return models.Unload{}, err
	}

	err = unload.FromRequestJSONB(requestJSON)
	if err != nil {
		return models.Unload{}, err
	}

	return unload, nil
}

func (r *Repository) UpdateUnloadStatus(ctx context.Context, id int64, status models.Status) error {
	query := `
		UPDATE unload_requests
		SET status = $2, updated_at = NOW()
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, id, status)
	return err
}

func (r *Repository) CompleteUnload(ctx context.Context, id int64, url string) error {
	query := `
		UPDATE unload_requests
		SET status = $2, url = $3, updated_at = NOW()
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, id, models.UnloadStatusCompleted, url)
	return err
}
