package auth

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	"github.com/DACA-Project/daca-api/internal/service/auth"
)

type Implementation struct {
	pb.UnimplementedAuthServiceServer
	svc *auth.Service
}

func NewAuthServiceServer(svc *auth.Service) *Implementation {
	return &Implementation{svc: svc}
}
