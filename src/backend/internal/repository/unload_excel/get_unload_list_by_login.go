package repository

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (r *Repository) GetUnloadListByLogin(
	ctx context.Context,
	login string,
) ([]export.Unload, error) {
	rows, err := r.queries.ListUnloadRequestsByAuthor(ctx, login)
	if err != nil {
		return nil, err
	}

	unloads := make([]export.Unload, 0, len(rows))
	for _, row := range rows {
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
			return nil, err
		}
		unloads = append(unloads, unload)
	}

	return unloads, nil
}
