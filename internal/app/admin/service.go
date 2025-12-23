package admin

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/admin/v1"
	"github.com/DACA-Project/daca-api/internal/service/admin"
)

type Implementation struct {
	pb.UnimplementedAdminServiceServer
	svc *admin.Service
}

func NewAdminServiceServer(svc *admin.Service) *Implementation {
	return &Implementation{svc: svc}
}
