package auth

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

// SetUserRegions delegates to the shared user-management policy.
func (s *Service) SetUserRegions(
	ctx context.Context,
	username string,
	regions region.Regions,
) (region.Regions, error) {
	return s.UpdateUserRegions(ctx, username, regions)
}
