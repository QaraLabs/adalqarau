package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/samber/lo"
)

// UserAction represents a user action with all details.
type UserAction struct {
	ID               int64
	Login            string
	FullName         string
	Indicator        int32
	IndicatorID      int64
	JointBidderArity int32
	Status           int32
	Reason           string
	CreatedAt        time.Time
	IsLatest         bool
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

	rows, err := s.queries.GetAdminRecentUserActions(ctx, db.GetAdminRecentUserActionsParams{
		Login:       lo.EmptyableToPtr(filter.Login),
		LimitCount:  filter.Limit,
		OffsetCount: offset,
	})
	if err != nil {
		return UserActionsResult{}, fmt.Errorf("%s: query actions: %w", op, err)
	}

	total, err := s.queries.CountAdminRecentUserActions(ctx, lo.EmptyableToPtr(filter.Login))
	if err != nil {
		return UserActionsResult{}, fmt.Errorf("%s: count actions: %w", op, err)
	}

	actions := make([]UserAction, len(rows))
	for i, row := range rows {
		reason := ""
		if row.Reason != nil {
			reason = *row.Reason
		}
		actions[i] = UserAction{
			ID:               row.ID,
			Login:            row.Login,
			FullName:         row.FullName,
			Indicator:        row.Indicator,
			IndicatorID:      row.IndicatorID,
			JointBidderArity: int32(lo.FromPtr(row.JointBidderArity)),
			Status:           row.Status,
			Reason:           reason,
			CreatedAt:        row.CreatedAt.Time,
			IsLatest:         row.IsLatest,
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
