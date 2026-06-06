package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) GetUnloadRequestByID(ctx context.Context, id int64) (export.Unload, error) {
	const op = "repository.Repository.GetUnloadRequestByID"

	row, err := r.queries.GetUnloadRequestByID(ctx, int32(id))
	if err != nil {
		return export.Unload{}, fmt.Errorf("%s: get unload request %d: %w", op, id, err)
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
