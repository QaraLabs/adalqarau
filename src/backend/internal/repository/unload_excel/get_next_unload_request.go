package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) GetNextUnloadRequest(ctx context.Context) (export.Unload, error) {
	const op = "repository.Repository.GetNextUnloadRequest"

	row, err := r.queries.GetNextUnloadRequest(ctx, int32(export.UnloadStatusCreated))
	if err != nil {
		return export.Unload{}, fmt.Errorf("%s: get next unload request: %w", op, err)
	}

	unload, err := unloadFromDB(
		row.ID,
		row.Request,
		row.Status,
		row.Url,
		row.Author,
		row.CreatedAt,
		row.UpdatedAt,
		row.Indicator,
	)
	if err != nil {
		return export.Unload{}, fmt.Errorf("%s: map unload request %d: %w", op, row.ID, err)
	}

	return unload, nil
}
