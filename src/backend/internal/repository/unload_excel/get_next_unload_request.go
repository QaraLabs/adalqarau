package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) GetNextUnloadRequest(ctx context.Context) (export.Unload, error) {
	row, err := r.queries.GetNextUnloadRequest(ctx, int32(export.UnloadStatusCreated))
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
