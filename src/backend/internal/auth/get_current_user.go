package auth

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
)

func (s *Service) GetCurrentUser(ctx context.Context) (auth.User, bool, error) {
	contextInfo, err := authctx.GetContextInfo(ctx)
	if err != nil {
		return auth.User{}, false, apperror.AccessDenied(
			err,
			apperror.ReasonAuthenticationRequired,
		)
	}

	user, err := s.getUserByUsername(ctx, contextInfo.Username)
	if err != nil {
		return auth.User{}, false, err
	}

	return user, s.canManageUser(ctx, user), nil
}
