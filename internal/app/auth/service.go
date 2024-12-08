package contract_diff

import (
	pb "github.com/DACA-Project/daca-api/internal/api/auth"
)

type Service interface {
	Login(username, password string) (string, error)
	ValidateToken(tokenString string) (bool, string, error)
}

type Implementation struct {
	pb.UnimplementedAuthServiceServer
	svc Service
}

func NewAuthServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
