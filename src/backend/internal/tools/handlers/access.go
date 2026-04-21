package handlers

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func EnsureNotViewer(ctx context.Context, message string) error {
	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return human_error.AccessDenied(nil, message)
	}

	return nil
}
