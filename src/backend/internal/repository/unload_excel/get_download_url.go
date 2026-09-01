package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetDownloadObject(ctx context.Context, id int64, scope export.AccessScope) (export.StorageObject, error) {
	const op = "repository.Repository.GetDownloadObject"

	object, err := r.queries.GetUnloadDownloadObject(ctx, db.GetUnloadDownloadObjectParams{
		ID:              int32(id),
		StatusCompleted: int32(export.UnloadStatusCompleted),
		UserID:          &scope.UserID,
		ContextLogin:    scope.Login,
		AdminOverride:   scope.AdminOverride,
		AllRegions:      scope.AllRegions,
		RegionIds:       scope.RegionIDs,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return export.StorageObject{}, export.ErrUnloadNotFound
		}
		return export.StorageObject{}, fmt.Errorf("%s: %w", op, err)
	}

	return export.StorageObject{
		Bucket:    *object.OutputBucket,
		Key:       *object.OutputKey,
		ExpiresAt: object.OutputExpiresAt.Time,
	}, nil
}
