package exports

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Store) GetUnloadListByLogin(
	ctx context.Context,
	login string,
	scope export.AccessScope,
) ([]export.Unload, error) {
	rows, err := r.queries.ListUnloadRequestsByAuthor(ctx, db.ListUnloadRequestsByAuthorParams{
		UserID:        &scope.UserID,
		ContextLogin:  scope.Login,
		AdminOverride: scope.AdminOverride,
		TargetLogin:   login,
		AllRegions:    scope.AllRegions,
		RegionIds:     scope.RegionIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("list unload requests by author: %w", err)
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
			row.OutputBucket,
			row.OutputKey,
			row.OutputExpiresAt,
		)
		if err != nil {
			return nil, fmt.Errorf("map unload request %d: %w", row.ID, err)
		}
		unloads = append(unloads, unload)
	}

	return unloads, nil
}
