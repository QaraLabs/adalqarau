package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) CancelUnload(ctx context.Context, id int64, scope export.AccessScope) error {
	const op = "repository.Repository.CancelUnload"

	_, err := r.queries.UpdateUnloadStatus(ctx, db.UpdateUnloadStatusParams{
		ID:               int32(id),
		ContextE2eRunID:  accessE2ERunID(scope),
		Status:           int32(export.UnloadStatusCanceled),
		StatusCreated:    int32(export.UnloadStatusCreated),
		StatusInProgress: int32(export.UnloadStatusInProgress),
		UserID:           &scope.UserID,
		ContextLogin:     scope.Login,
		AdminOverride:    scope.AdminOverride,
		AllRegions:       scope.AllRegions,
		RegionIds:        scope.RegionIDs,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return export.ErrUnloadNotFound
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
