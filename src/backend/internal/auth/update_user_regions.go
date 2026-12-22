package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

// UpdateUserRegions updates a user the actor is allowed to manage.
func (s *Service) UpdateUserRegions(
	ctx context.Context,
	username string,
	regions region.Regions,
) (region.Regions, error) {
	if username == "" {
		return nil, apperror.BadRequest(nil, apperror.ReasonUsernameRequired)
	}
	if err := s.ensureCanAttemptManageUser(ctx); err != nil {
		return nil, err
	}

	// An empty list means every region wherever access is checked, so clearing
	// the list would widen access. Every region is granted by naming it.
	if len(regions) == 0 {
		return nil, apperror.BadRequest(nil, apperror.ReasonUserRegionsRequired)
	}

	// Validate regions array
	if validationErr := validateUserRegions(regions); validationErr != nil {
		return nil, apperror.BadRequest(
			validationErr,
			apperror.ReasonInvalidUserRegions,
		)
	}

	// Get user by username to find their ID
	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if err = s.ensureMutableUser(user); err != nil {
		return nil, err
	}
	if err = s.ensureCanManageUser(ctx, user); err != nil {
		return nil, err
	}

	// Update the user's regions
	err = s.repository.UpdateUserRegions(ctx, user.ID, regions)
	if err != nil {
		return nil, err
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
