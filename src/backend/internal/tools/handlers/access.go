package handlers

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func EnsureNotViewer(ctx context.Context, message string) error {
	const op = "handlers.EnsureNotViewer"

	if roles, ok := context_info.GetRoles(ctx); ok && roles.IsViewerOnly() {
		return human_error.AccessDenied(fmt.Errorf("%s: viewer access denied", op), message)
	}

	return nil
}

func EnsureAnyRole(ctx context.Context, allowedRoles auth.UserRoles, message string) error {
	const op = "handlers.EnsureAnyRole"

	roles, ok := context_info.GetRoles(ctx)
	if !ok {
		return human_error.AccessDenied(
			fmt.Errorf("%s: roles not found", op),
			human_error.MsgAccessDeniedAuthenticationRequired,
		)
	}

	if !roles.Overlaps(allowedRoles) {
		return human_error.AccessDenied(fmt.Errorf("%s: role access denied", op), message)
	}

	return nil
}
