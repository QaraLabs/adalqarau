package handlers

import (
	"context"
	"fmt"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func EnsureNotViewer(ctx context.Context, message string) error {
	const op = "handlers.EnsureNotViewer"

	if roles, ok := context_info.GetRoles(ctx); ok && roles.IsViewer() {
		return human_error.AccessDenied(fmt.Errorf("%s: viewer access denied", op), message)
	}

	return nil
}
