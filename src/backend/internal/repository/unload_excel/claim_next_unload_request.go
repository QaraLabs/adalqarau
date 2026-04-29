package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) ClaimNextUnloadRequest(ctx context.Context) (export.Unload, error) {
	row, err := r.queries.ClaimNextUnloadRequest(ctx, db.ClaimNextUnloadRequestParams{
		Status:   int32(export.UnloadStatusCreated),
		Status_2: int32(export.UnloadStatusInProgress),
	})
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
