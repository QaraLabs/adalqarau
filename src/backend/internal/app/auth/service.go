package auth

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1/authv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
)

type Implementation struct {
	svc *auth.Service
}

var _ authv1connect.AuthServiceHandler = (*Implementation)(nil)

func NewAuthServiceServer(svc *auth.Service) *Implementation {
	return &Implementation{svc: svc}
}
