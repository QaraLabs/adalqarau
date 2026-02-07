package auth

import (
	"github.com/DACA-Project/daca/src/backend/internal/pb/auth/v1/authv1connect"
	"github.com/DACA-Project/daca/src/backend/internal/service/auth"
)

type Implementation struct {
	svc *auth.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ authv1connect.AuthServiceHandler = (*Implementation)(nil)

func NewAuthServiceServer(svc *auth.Service) *Implementation {
	return &Implementation{svc: svc}
}
