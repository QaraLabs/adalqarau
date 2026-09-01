package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

type Unload = adminmodel.Unload
type UnloadsFilter = adminmodel.UnloadsFilter

func publicationObjectID(bucket, key string) string {
	hash := sha256.Sum256([]byte(bucket + "\x00" + key))
	return hex.EncodeToString(hash[:16])
}

type UnloadsResult struct {
	Unloads                               []Unload
	TotalCount                            int64
	CurrentPage, TotalPages, CurrentLimit int32
}

func (s *Service) GetUnloads(ctx context.Context, filter UnloadsFilter) (UnloadsResult, error) {
	const op = "admin.Service.GetUnloads"
	pagination, err := normalizeAdminPagination(filter.Page, filter.Limit)
	if err != nil {
		return UnloadsResult{}, err
	}
	filter.Page, filter.Limit = pagination.Page, pagination.Limit
	filter.Offset = int64(pagination.Offset)
	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return UnloadsResult{}, apperror.AccessDenied(err, apperror.ReasonAuthenticationRequired)
	}
	if !ctxInfo.Roles.IsAdmin() {
		return UnloadsResult{}, apperror.AccessDenied(nil, apperror.ReasonAdminRequired)
	}
	unloads, total, err := s.repository.GetUnloads(ctx, filter)
	if err != nil {
		return UnloadsResult{}, fmt.Errorf("%s: %w", op, err)
	}
	return UnloadsResult{Unloads: unloads, TotalCount: total, CurrentPage: filter.Page, TotalPages: totalPages(total, filter.Limit), CurrentLimit: filter.Limit}, nil
}
