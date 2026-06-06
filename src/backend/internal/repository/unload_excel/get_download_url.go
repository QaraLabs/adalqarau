package repository

import (
	"context"
	"fmt"
)

func (r *Repository) GetDownloadURL(ctx context.Context, id int64) (string, error) {
	const op = "repository.Repository.GetDownloadURL"

	url, err := r.queries.GetUnloadDownloadURL(ctx, int32(id))
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return url, nil
}
