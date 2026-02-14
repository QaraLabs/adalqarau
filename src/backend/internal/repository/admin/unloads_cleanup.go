package admin

import (
	"context"
	"fmt"
	"time"
)

type Unload struct {
	ID        int64
	Author    string
	Status    int32
	Indicator int32
	URL       string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type StorageObject struct {
	Bucket    string
	ObjectKey string
}

func (r *Repository) GetUnloadByID(ctx context.Context, unloadID int64) (*Unload, error) {
	const op = "Repository.GetUnloadByID"

	const query = `
		SELECT id, url
		FROM unload_requests
		WHERE id = $1
		LIMIT 1`

	var unload Unload
	if err := r.pool.QueryRow(ctx, query, unloadID).Scan(&unload.ID, &unload.URL); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &unload, nil
}

func (r *Repository) DeleteUnloadByID(ctx context.Context, unloadID int64) error {
	const op = "Repository.DeleteUnloadByID"

	const query = `
		DELETE FROM unload_requests
		WHERE id = $1
		RETURNING id`

	var deletedID int64
	if err := r.pool.QueryRow(ctx, query, unloadID).Scan(&deletedID); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *Repository) ListUnloadURLs(ctx context.Context) ([]string, error) {
	const op = "Repository.ListUnloadURLs"

	const query = `
		SELECT url
		FROM unload_requests
		WHERE url IS NOT NULL AND TRIM(url) <> ''`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: query unload urls: %w", op, err)
	}
	defer rows.Close()

	urls := make([]string, 0)
	for rows.Next() {
		var rawURL string
		if scanErr := rows.Scan(&rawURL); scanErr != nil {
			return nil, fmt.Errorf("%s: scan unload url: %w", op, scanErr)
		}
		urls = append(urls, rawURL)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: iterate unload urls: %w", op, rowsErr)
	}

	return urls, nil
}

func (r *Repository) ListCompanyReportStorageObjects(ctx context.Context) ([]StorageObject, error) {
	const op = "Repository.ListCompanyReportStorageObjects"

	const query = `
		SELECT bucket, object_key
		FROM company_reports
		WHERE TRIM(object_key) <> ''`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: query report objects: %w", op, err)
	}
	defer rows.Close()

	objects := make([]StorageObject, 0)
	for rows.Next() {
		var object StorageObject
		if scanErr := rows.Scan(&object.Bucket, &object.ObjectKey); scanErr != nil {
			return nil, fmt.Errorf("%s: scan report object: %w", op, scanErr)
		}
		objects = append(objects, object)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: iterate report objects: %w", op, rowsErr)
	}

	return objects, nil
}

func (r *Repository) TruncateExportsTables(ctx context.Context) error {
	const op = "Repository.TruncateExportsTables"

	const query = `
		TRUNCATE TABLE unload_requests, company_reports RESTART IDENTITY`

	if _, err := r.pool.Exec(ctx, query); err != nil {
		return fmt.Errorf("%s: truncate export tables: %w", op, err)
	}

	return nil
}
