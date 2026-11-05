package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

type Unload = adminmodel.Unload
type UnloadsFilter = adminmodel.UnloadsFilter

func publicationObjectID(bucket, key string) string {
	hash := sha256.Sum256([]byte(bucket + "\x00" + key))
	return hex.EncodeToString(hash[:16])
}

type UnloadsResult struct {
	Unloads                   []Unload
	TotalCount                int64
	CurrentPage, CurrentLimit int32
}

func (s *Service) GetUnloads(ctx context.Context, filter UnloadsFilter) (UnloadsResult, error) {
	pagination, err := normalizeAdminPagination(filter.Page, filter.Limit)
	if err != nil {
		return UnloadsResult{}, err
	}
	filter.Page, filter.Limit = pagination.Page, pagination.Limit
	filter.Offset = int64(pagination.Offset)
	ctxInfo, err := authctx.GetContextInfo(ctx)
	if err != nil {
		return UnloadsResult{}, apperror.AccessDenied(err, apperror.ReasonAuthenticationRequired)
	}
	if !ctxInfo.Roles.IsAdmin() {
		return UnloadsResult{}, apperror.AccessDenied(nil, apperror.ReasonAdminRequired)
	}
	unloads, total, err := s.repository.GetUnloads(ctx, filter)
	if err != nil {
		return UnloadsResult{}, err
	}
	return UnloadsResult{Unloads: unloads, TotalCount: total, CurrentPage: filter.Page, CurrentLimit: filter.Limit}, nil
}

func normalizeAdminPagination(page, limit int32) (export.Pagination, error) {
	pagination, err := export.NormalizePagination(page, limit)
	if err != nil {
		return export.Pagination{}, apperror.BadRequest(err, apperror.ReasonInvalidPagination)
	}
	return pagination, nil
}
