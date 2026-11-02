package admin

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1/adminv1connect"
)

type Handler struct {
	svc *Service
}

// Ensure Handler implements the Connect handler interface.
var _ adminv1connect.AdminServiceHandler = (*Handler)(nil)

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}
