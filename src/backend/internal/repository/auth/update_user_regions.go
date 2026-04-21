package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/jackc/pgx/v5/pgtype"
)

// UpdateUserRegions updates the authorized regions for a specific user.
func (r *Repository) UpdateUserRegions(
	ctx context.Context,
	userID int32,
	regions region.Regions,
) error {
	const op = "Repository.UpdateUserRegions"

	if len(regions) == 0 {
		return fmt.Errorf("%s: regions array cannot be empty", op)
	}

	const query = `
		UPDATE users
		SET regions = $2
		WHERE id = $1;
	`

	regionIDs := regions.ToInt32s()
	array := pgtype.Array[int32]{
		Elements: regionIDs,
		Dims:     []pgtype.ArrayDimension{{Length: int32(len(regionIDs)), LowerBound: 1}},
		Valid:    true,
	}

	if _, err := r.pool.Exec(ctx, query, userID, array); err != nil {
		return fmt.Errorf("%s: failed to update regions for user %d: %w", op, userID, err)
	}

	return nil
}
