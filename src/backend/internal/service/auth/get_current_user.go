package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (s *Service) GetCurrentUser(ctx context.Context) (auth.User, error) {
	const op = "auth.Service.GetCurrentUser"

	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return auth.User{}, human_error.AccessDenied(
			err,
			human_error.MsgAccessDeniedAuthenticationRequired,
		)
	}

	user, err := s.getUserByUsername(ctx, contextInfo.Username)
	if err != nil {
		return auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}
