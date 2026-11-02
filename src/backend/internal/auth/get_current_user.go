package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
)

func (s *Service) GetCurrentUser(ctx context.Context) (auth.User, bool, error) {
	const op = "auth.Service.GetCurrentUser"

	contextInfo, err := authctx.GetContextInfo(ctx)
	if err != nil {
		return auth.User{}, false, apperror.AccessDenied(
			err,
			apperror.ReasonAuthenticationRequired,
		)
	}

	user, err := s.getUserByUsername(ctx, contextInfo.Username)
	if err != nil {
		return auth.User{}, false, fmt.Errorf("%s: %w", op, err)
	}

	return user, s.canManageUser(ctx, user), nil
}
