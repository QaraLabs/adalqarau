package auth

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1/authv1connect"
)

type Handler struct {
	svc *Service
}

var _ authv1connect.AuthServiceHandler = (*Handler)(nil)

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}
