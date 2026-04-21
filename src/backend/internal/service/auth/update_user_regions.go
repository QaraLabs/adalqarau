package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// UpdateUserRegions updates the authorized regions for a specific user (admin only).
func (s *Service) UpdateUserRegions(
	ctx context.Context,
	username string,
	regions region.Regions,
) (region.Regions, error) {
	const op = "Service.UpdateUserRegions"

	// Check if the current user has admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется администраторские права",
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return nil, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется администраторские права",
		)
	}

	if username == "" {
		return nil, human_error.BadRequest(err, "Имя пользователя обязательно")
	}

	// Validate regions array
	if validationErr := validateUserRegions(regions); validationErr != nil {
		return nil, human_error.BadRequest(
			validationErr,
			fmt.Sprintf("Неверные регионы: %v", validationErr),
		)
	}

	// Get user by username to find their ID
	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Update the user's regions
	err = s.repo.UpdateUserRegions(ctx, user.ID, regions)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return regions, nil
}

// validateUserRegions validates the regions array according to business rules:
// - Values must be valid Region enum values.
// - No duplicate values allowed.
func validateUserRegions(regions region.Regions) error {
	if len(regions) == 0 {
		return errors.New("список регионов не может быть пустым")
	}

	seen := make(map[region.Region]bool)
	for _, r := range regions {
		// Check if region is valid
		if !r.IsValid() {
			return fmt.Errorf("регион '%s' недопустим", r.String())
		}

		// Skip REGION_UNSPECIFIED
		if r == region.Unspecified {
			return fmt.Errorf("регион '%s' не может быть использован", r.String())
		}

		// Check for duplicates
		if seen[r] {
			return fmt.Errorf("регион '%s' повторяется", r.String())
		}
		seen[r] = true
	}

	return nil
}
