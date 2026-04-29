package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) GetUnloadRequestByID(ctx context.Context, id int64) (export.Unload, error) {
	row, err := r.queries.GetUnloadRequestByID(ctx, int32(id))
	if err != nil {
		return export.Unload{}, err
	}

	return unloadFromDB(
		row.ID,
		row.Request,
		row.Status,
		row.Url,
		row.Author,
		row.CreatedAt,
		row.UpdatedAt,
		row.Indicator,
	)
}
