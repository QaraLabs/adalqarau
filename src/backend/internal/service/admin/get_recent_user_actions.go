package admin

import (
	"context"
	"fmt"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
)

type UserAction = adminmodel.UserAction
type UserActionsFilter = adminmodel.UserActionsFilter
type UserActionsResult struct {
	Actions                        []UserAction
	TotalCount                     int64
	CurrentPage, TotalPages, Limit int32
}

func (s *Service) GetRecentUserActions(ctx context.Context, filter UserActionsFilter) (UserActionsResult, error) {
	const op = "admin.Service.GetRecentUserActions"
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	actions, total, err := s.repository.GetRecentUserActions(ctx, filter)
	if err != nil {
		return UserActionsResult{}, fmt.Errorf("%s: %w", op, err)
	}
	return UserActionsResult{Actions: actions, TotalCount: total, CurrentPage: filter.Page, TotalPages: totalPages(total, filter.Limit), Limit: filter.Limit}, nil
}
