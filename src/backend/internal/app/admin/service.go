package admin

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1/adminv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
)

type Implementation struct {
	svc *admin.Service
}

// Ensure Implementation implements the Connect handler interface.
var _ adminv1connect.AdminServiceHandler = (*Implementation)(nil)

func NewAdminServiceServer(svc *admin.Service) *Implementation {
	return &Implementation{svc: svc}
}
