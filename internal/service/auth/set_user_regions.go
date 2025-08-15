package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/tools/context/context_info"

	"github.com/DACA-Project/daca-api/internal/model/region"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

// SetUserRegions sets the regions for a specific user (admin only).
func (s *Service) SetUserRegions(
	ctx context.Context,
	username string,
	regions region.Regions,
) (region.Regions, error) {
	const op = "Service.SetUserRegions"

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

	// Validate regions
	if validateErr := validateRegions(regions); validateErr != nil {
		return nil, human_error.BadRequest(validateErr, validateErr.Error())
	}

	// Get user by username to find their ID
	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Set the user's regions
	err = s.repo.UpdateUserRegions(ctx, user.ID, regions)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return regions, nil
}

// validateRegions validates that regions are in range 0-20 and have no duplicates.
func validateRegions(regions region.Regions) error {
	if len(regions) == 0 {
		return errors.New("регионы не могут быть пустыми")
	}

	seen := make(map[region.Region]bool)
	for _, region := range regions {
		if region < 0 || region > 20 {
			return fmt.Errorf("регион %d должен быть в диапазоне от 0 до 20", region)
		}
		if seen[region] {
			return fmt.Errorf("регион %d дублируется в списке", region)
		}
		seen[region] = true
	}

	return nil
}
