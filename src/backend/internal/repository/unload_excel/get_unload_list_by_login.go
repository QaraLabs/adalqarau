package repository

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) GetUnloadListByLogin(
	ctx context.Context,
	login string,
	scope export.AccessScope,
) ([]export.Unload, error) {
	const op = "repository.Repository.GetUnloadListByLogin"

	rows, err := r.queries.ListUnloadRequestsByAuthor(ctx, db.ListUnloadRequestsByAuthorParams{
		UserID:          &scope.UserID,
		ContextE2eRunID: accessE2ERunID(scope),
		ContextLogin:    scope.Login,
		AdminOverride:   scope.AdminOverride,
		TargetLogin:     login,
		AllRegions:      scope.AllRegions,
		RegionIds:       scope.RegionIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: list unload requests by author: %w", op, err)
	}

	unloads := make([]export.Unload, 0, len(rows))
	for _, row := range rows {
		var unload export.Unload
		unload, err = unloadFromDB(
			row.ID,
			row.Request,
			row.Status,
			row.Url,
			row.Author,
			row.CreatedAt,
			row.UpdatedAt,
			row.Indicator,
			row.E2eActorID,
			row.E2eRunID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: map unload request %d: %w", op, row.ID, err)
		}
		unloads = append(unloads, unload)
	}

	return unloads, nil
}
