package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

func (r *Repository) UpdateUserRegions(
	ctx context.Context,
	userID int32,
	regions region.Regions,
) error {
	const op = "Repository.UpdateUserRegions"

	if len(regions) == 0 {
		return fmt.Errorf("%s: regions array cannot be empty", op)
	}

	if err := r.queries.UpdateUserRegions(ctx, db.UpdateUserRegionsParams{
		ID:       userID,
		RegionID: regions.ToInt32s(),
	}); err != nil {
		return fmt.Errorf("%s: failed to update regions for user %d: %w", op, userID, err)
	}

	return nil
}
