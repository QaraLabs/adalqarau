package riskindicators

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/pgconv"
)

// Repository holds which roles may read the admin-only risk indicators.
type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) CanAccess(ctx context.Context, roleIDs []int32, indicator string) (bool, error) {
	allowed, err := r.queries.CanAccessIndicator(ctx, db.CanAccessIndicatorParams{RoleIds: roleIDs, Indicator: indicator})
	if err != nil {
		return false, fmt.Errorf("check indicator access: %w", err)
	}
	return allowed, nil
}

func (r *Repository) CheckAccessFlags(ctx context.Context, roleIDs []int32) ([]indicatormodel.AccessFlag, error) {
	rows, err := r.queries.CheckIndicatorAccessFlags(ctx, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("check indicator access flags: %w", err)
	}
	flags := make([]indicatormodel.AccessFlag, 0, len(rows))
	for _, row := range rows {
		flags = append(flags, indicatormodel.AccessFlag{
			Indicator: row.Indicator, Enabled: row.Enabled, AllowedRoleIDs: row.AllowedRoleIds,
			Description: row.Description, UpdatedAt: pgconv.TimestamptzPtr(row.UpdatedAt),
			Accessible: row.Accessible,
		})
	}
	return flags, nil
}
