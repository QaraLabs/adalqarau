package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
)

// UserAction represents a user action with all details.
type UserAction struct {
	ID          int64
	Login       string
	FullName    string
	Indicator   int32
	IndicatorID int64
	Status      int32
	Reason      string
	CreatedAt   time.Time
	IsLatest    bool
}

// UserActionsFilter contains filter parameters.
type UserActionsFilter struct {
	Login string
	Page  int32
	Limit int32
}

// UserActionsResult contains the result of GetRecentUserActions.
type UserActionsResult struct {
	Actions     []UserAction
	TotalCount  int64
	CurrentPage int32
	TotalPages  int32
	Limit       int32
}

// GetRecentUserActions returns a paginated list of recent user actions.
func (s *Service) GetRecentUserActions(
	ctx context.Context,
	filter UserActionsFilter,
) (UserActionsResult, error) {
	const op = "admin.Service.GetRecentUserActions"

	// Apply default pagination values
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}

	offset := (filter.Page - 1) * filter.Limit

	repoFilter := admin.UserActionsFilter{
		Login:  filter.Login,
		Limit:  filter.Limit,
		Offset: offset,
	}

	repoActions, total, err := s.repo.GetRecentUserActions(ctx, repoFilter)
	if err != nil {
		return UserActionsResult{}, fmt.Errorf("%s: %w", op, err)
	}

	actions := make([]UserAction, len(repoActions))
	for i, ra := range repoActions {
		reason := ""
		if ra.Reason != nil {
			reason = *ra.Reason
		}
		actions[i] = UserAction{
			ID:          ra.ID,
			Login:       ra.Login,
			FullName:    ra.FullName,
			Indicator:   ra.Indicator,
			IndicatorID: ra.IndicatorID,
			Status:      ra.Status,
			Reason:      reason,
			CreatedAt:   ra.CreatedAt,
			IsLatest:    ra.IsLatest,
		}
	}

	totalPages := int32(0)
	if total > 0 && filter.Limit > 0 {
		totalPages = int32((total + int64(filter.Limit) - 1) / int64(filter.Limit))
	}

	return UserActionsResult{
		Actions:     actions,
		TotalCount:  total,
		CurrentPage: filter.Page,
		TotalPages:  totalPages,
		Limit:       filter.Limit,
	}, nil
}
