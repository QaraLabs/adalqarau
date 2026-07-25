package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetDownloadURL(ctx context.Context, id int64, scope export.AccessScope) (string, error) {
	const op = "repository.Repository.GetDownloadURL"

	url, err := r.queries.GetUnloadDownloadURL(ctx, db.GetUnloadDownloadURLParams{
		ID:              int32(id),
		ContextE2eRunID: accessE2ERunID(scope),
		UserID:          &scope.UserID,
		ContextLogin:    scope.Login,
		AdminOverride:   scope.AdminOverride,
		AllRegions:      scope.AllRegions,
		RegionIds:       scope.RegionIDs,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", export.ErrUnloadNotFound
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return url, nil
}
