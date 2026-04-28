package repository

import "context"

func (r *Repository) GetDownloadURL(ctx context.Context, id int64) (string, error) {
	return r.queries.GetUnloadDownloadURL(ctx, int32(id))
}
