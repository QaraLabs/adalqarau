package auth

import (
	"context"
	"fmt"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// SetUserRegions sets the regions for a specific user (admin only).
func (s *Service) SetUserRegions(
	ctx context.Context,
	username string,
	regions region.Regions,
) (region.Regions, error) {
	const op = "auth.Service.SetUserRegions"

	// Check if the current user has admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.AccessDenied(
			err,
			human_error.MsgAccessDeniedAdminRightsRequired,
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return nil, human_error.AccessDenied(
			err,
			human_error.MsgAccessDeniedAdminRightsRequired,
		)
	}

	if username == "" {
		return nil, human_error.BadRequest(err, human_error.MsgUsernameRequired)
	}

	// Validate regions
	if validateErr := validateRegions(regions); validateErr != nil {
		return nil, human_error.BadRequest(validateErr, validateErr.Error())
	}

	// Get user by username to find their ID
	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if err = s.ensureMutableUser(user); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Set the user's regions
	err = s.updateUserRegions(ctx, user.ID, regions)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return regions, nil
}

// validateRegions validates that regions are in range 0-20 and have no duplicates.
func validateRegions(regions region.Regions) error {
	return validateUserRegions(regions)
}
