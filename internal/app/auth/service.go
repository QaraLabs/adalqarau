package auth

import (
	pb "github.com/DACA-Project/daca-api/internal/api/auth"
	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	Login(username, password string) (token models.Token, regions []int32, err error)
	Register(username, password string, regions []int32) (token models.Token, err error)
	ValidateToken(tokenString string) (valid bool, username string, expiresAt int64, regions []int32, err error)
	RefreshToken(oldRefreshToken string) (token models.Token, regions []int32, err error)
}

type Implementation struct {
	pb.UnimplementedAuthServiceServer
	svc Service
}

func NewAuthServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
