package repository

import (
	"context"
	"database/sql"

	"github.com/DACA-Project/daca-api/internal/models"
)

type Repository struct {
	db *sql.DB
}

func NewUnloadExcelRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUnload(ctx context.Context, unload models.Unload) (int64, error) {
	query := `
		INSERT INTO unload_requests (priority, request, status, url, author, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING id`

	var id int64

	requestJSON, err := unload.ToRequestJSONB()
	if err != nil {
		return 0, err
	}

	err = r.db.QueryRowContext(
		ctx,
		query,
		unload.Priority,
		requestJSON,
		unload.Status,
		unload.URL,
		unload.Author,
	).Scan(&id)

	return id, err
}

func (r *Repository) GetUnloadList(ctx context.Context) ([]models.Unload, error) {
	query := `
		SELECT id, priority, request, status, url, author, created_at, updated_at
		FROM unload_requests`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var unloads []models.Unload
	for rows.Next() {
		var unload models.Unload
		var requestJSON []byte

		err := rows.Scan(
			&unload.ID,
			&unload.Priority,
			&requestJSON,
			&unload.Status,
			&unload.URL,
			&unload.Author,
			&unload.CreatedAt,
			&unload.UpdatedAt,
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

func (r *Repository) GetUnloadListByLogin(ctx context.Context, login string) ([]models.Unload, error) {
	query := `
		SELECT id, priority, request, status, url, author, created_at, updated_at
		FROM unload_requests
		WHERE author = $1`

	rows, err := r.db.QueryContext(ctx, query, login)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var unloads []models.Unload
	for rows.Next() {
		var unload models.Unload
		var requestJSON []byte

		err := rows.Scan(
			&unload.ID,
			&unload.Priority,
			&requestJSON,
			&unload.Status,
			&unload.URL,
			&unload.Author,
			&unload.CreatedAt,
			&unload.UpdatedAt,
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

	_, err := r.db.ExecContext(ctx, query, id, models.UnloadStatusCanceled)
	return err
}

func (r *Repository) GetDownloadURL(ctx context.Context, id int64) (string, error) {
	query := `
		SELECT url
		FROM unload_requests
		WHERE id = $1`

	var url string
	err := r.db.QueryRowContext(ctx, query, id).Scan(&url)
	return url, err
}
