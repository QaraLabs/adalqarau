package auth

import (
	"context"
	"fmt"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// UpdateUserRegions updates authorized regions. Admins can update any user;
// regular users can update only their own region preferences.
func (s *Service) UpdateUserRegions(
	ctx context.Context,
	username string,
	regions region.Regions,
) (region.Regions, error) {
	const op = "auth.Service.UpdateUserRegions"

	// Check if the current user has admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.AccessDenied(
			err,
			human_error.MsgAccessDeniedAdminRightsRequired,
		)
	}

	if username == "" {
		return nil, human_error.BadRequest(err, human_error.MsgUsernameRequired)
	}

	if !contextInfo.Roles.IsAdmin() && contextInfo.Username != username {
		return nil, human_error.AccessDenied(
			err,
			human_error.MsgAccessDeniedAdminRightsRequired,
		)
	}

	// Validate regions array
	if validationErr := validateUserRegions(regions); validationErr != nil {
		return nil, human_error.BadRequest(
			validationErr,
			fmt.Sprintf("Неверные регионы: %v", validationErr),
		)
	}

	// Get user by username to find their ID
	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if err = s.ensureMutableUser(user); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Update the user's regions
	err = s.updateUserRegions(ctx, user.ID, regions)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return regions, nil
}

// validateUserRegions validates the regions array according to business rules:
// - Values must be valid Region enum values.
// - No duplicate values allowed.
func validateUserRegions(regions region.Regions) error {
	seen := make(map[region.Region]bool)
	for _, r := range regions {
		// Check if region is valid
		if !r.IsValid() {
			return fmt.Errorf("регион '%s' недопустим", r.String())
		}

		// Check for duplicates
		if seen[r] {
			return fmt.Errorf("регион '%s' повторяется", r.String())
		}
		seen[r] = true
	}

	return nil
}
