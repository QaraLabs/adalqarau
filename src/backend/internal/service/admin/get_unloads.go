package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/samber/lo"
)

type Unload struct {
	ID                              int64
	Author                          string
	Status                          int32
	Indicator                       int32
	URL                             string
	CreatedAt                       time.Time
	UpdatedAt                       time.Time
	PublicationReconciliationFailed bool
	PublicationObjectID             string
	PublicationAttempts             int32
	PublicationNextRetryAt          *time.Time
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
			human_error.MsgAccessDeniedAuthenticationRequired,
		)
	}

	if !ctxInfo.Roles.IsAdmin() {
		return UnloadsResult{}, human_error.AccessDenied(
			nil,
			human_error.MsgAccessDeniedAdminRequired,
		)
	}

	offset := (filter.Page - 1) * filter.Limit

	rows, err := s.queries.GetAdminUnloads(ctx, db.GetAdminUnloadsParams{
		Author:      lo.EmptyableToPtr(filter.Author),
		LimitCount:  filter.Limit,
		OffsetCount: offset,
	})
	if err != nil {
		return UnloadsResult{}, fmt.Errorf("%s: query unloads: %w", op, err)
	}

	total, err := s.queries.CountAdminUnloads(ctx, lo.EmptyableToPtr(filter.Author))
	if err != nil {
		return UnloadsResult{}, fmt.Errorf("%s: count unloads: %w", op, err)
	}

	unloads := make([]Unload, len(rows))
	for i, row := range rows {
		unloads[i] = Unload{
			ID:                              int64(row.ID),
			Author:                          row.Author,
			Status:                          row.Status,
			Indicator:                       row.Indicator,
			URL:                             row.Url,
			CreatedAt:                       row.CreatedAt.Time,
			UpdatedAt:                       row.UpdatedAt.Time,
			PublicationReconciliationFailed: row.PublicationReconciliationFailed != nil && *row.PublicationReconciliationFailed,
			PublicationAttempts:             row.PublicationCleanupAttempts,
		}
		if row.PublicationBucket != nil && row.PublicationKey != nil {
			unloads[i].PublicationObjectID = publicationObjectID(*row.PublicationBucket, *row.PublicationKey)
		}
		if row.PublicationCleanupRetryNotBefore.Valid {
			nextRetryAt := row.PublicationCleanupRetryNotBefore.Time
			unloads[i].PublicationNextRetryAt = &nextRetryAt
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

func publicationObjectID(bucket, key string) string {
	objectHash := sha256.Sum256([]byte(bucket + "\x00" + key))
	return hex.EncodeToString(objectHash[:16])
}
