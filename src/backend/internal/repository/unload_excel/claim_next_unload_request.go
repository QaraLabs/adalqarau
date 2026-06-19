package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) ClaimNextUnloadRequest(ctx context.Context) (export.Unload, error) {
	const op = "repository.Repository.ClaimNextUnloadRequest"

	row, err := r.queries.ClaimNextUnloadRequest(ctx, db.ClaimNextUnloadRequestParams{
		StatusCreated:    int32(export.UnloadStatusCreated),
		StatusInProgress: int32(export.UnloadStatusInProgress),
	})
	if err != nil {
		return export.Unload{}, fmt.Errorf("%s: claim next unload request: %w", op, err)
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
