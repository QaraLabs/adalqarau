package repository

import "context"

func (r *Repository) GetDownloadURL(ctx context.Context, id int64) (string, error) {
	query := `
		SELECT url
		FROM unload_requests
		WHERE id = $1`

	var url string
	err := r.pool.QueryRow(ctx, query, id).Scan(&url)
	return url, err
}
