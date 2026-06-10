package admin

import (
	"context"
	"fmt"
	"time"

	adminrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/admin"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

type Unload struct {
	ID        int64
	Author    string
	Status    int32
	Indicator int32
	URL       string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UnloadsFilter struct {
	Author string
	Page   int32
	Limit  int32
}

type UnloadsResult struct {
	Unloads      []Unload
	TotalCount   int64
	CurrentPage  int32
	TotalPages   int32
	CurrentLimit int32
}

func (s *Service) GetUnloads(ctx context.Context, filter UnloadsFilter) (UnloadsResult, error) {
	const op = "admin.Service.GetUnloads"

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return UnloadsResult{}, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется аутентификация",
		)
	}

	if !ctxInfo.Roles.IsAdmin() {
		return UnloadsResult{}, human_error.AccessDenied(
			nil,
			"Доступ запрещен: требуются права администратора",
		)
	}

	offset := (filter.Page - 1) * filter.Limit

	repoFilter := adminrepo.UnloadsFilter{
		Author: filter.Author,
		Limit:  filter.Limit,
		Offset: offset,
	}

	repoUnloads, err := s.repo.GetUnloads(ctx, repoFilter)
	if err != nil {
		return UnloadsResult{}, fmt.Errorf("%s: %w", op, err)
	}

	total, err := s.repo.CountUnloads(ctx, repoFilter)
	if err != nil {
		return UnloadsResult{}, fmt.Errorf("%s: %w", op, err)
	}

	unloads := make([]Unload, len(repoUnloads))
	for i, ru := range repoUnloads {
		unloads[i] = Unload{
			ID:        ru.ID,
			Author:    ru.Author,
			Status:    ru.Status,
			Indicator: ru.Indicator,
			URL:       ru.URL,
			CreatedAt: ru.CreatedAt,
			UpdatedAt: ru.UpdatedAt,
		}
	}

	totalPages := int32(0)
	if total > 0 {
		totalPages = int32((total + int64(filter.Limit) - 1) / int64(filter.Limit))
	}

	return UnloadsResult{
		Unloads:      unloads,
		TotalCount:   total,
		CurrentPage:  filter.Page,
		TotalPages:   totalPages,
		CurrentLimit: filter.Limit,
	}, nil
}
