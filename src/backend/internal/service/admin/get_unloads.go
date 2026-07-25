package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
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
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return UnloadsResult{}, human_error.AccessDenied(err, human_error.MsgAccessDeniedAuthenticationRequired)
	}
	if !ctxInfo.Roles.IsAdmin() {
		return UnloadsResult{}, human_error.AccessDenied(nil, human_error.MsgAccessDeniedAdminRequired)
	}
	unloads, total, err := s.repository.GetUnloads(ctx, filter)
	if err != nil {
		return UnloadsResult{}, fmt.Errorf("%s: %w", op, err)
	}
	return UnloadsResult{Unloads: unloads, TotalCount: total, CurrentPage: filter.Page, TotalPages: totalPages(total, filter.Limit), CurrentLimit: filter.Limit}, nil
}
