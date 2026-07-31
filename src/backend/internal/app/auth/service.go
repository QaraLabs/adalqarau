package auth

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1/authv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
)

type GoogleSignInFunc func(ctx context.Context, credential string) (string, string, error)

type Implementation struct {
	svc          *auth.Service
	googleSignIn GoogleSignInFunc
}

var _ authv1connect.AuthServiceHandler = (*Implementation)(nil)

func NewAuthServiceServer(svc *auth.Service) *Implementation {
	return &Implementation{svc: svc}
}

func (impl *Implementation) WithGoogleSignIn(signIn GoogleSignInFunc) *Implementation {
	impl.googleSignIn = signIn
	return impl
}
