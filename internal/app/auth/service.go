package auth

import (
	pb "github.com/DACA-Project/daca-api/internal/api/auth"
)

type Service interface {
	Login(username, password string) (accessToken, refreshToken string, expiresIn int64, err error)
	Register(username, password string) (accessToken, refreshToken string, expiresIn int64, err error)
	ValidateToken(tokenString string) (valid bool, username string, regions []int32, expiresAt int64, err error)
	RefreshToken(oldRefreshToken string) (newAccessToken, newRefreshToken string, expiresIn int64, err error)
}

type Implementation struct {
	pb.UnimplementedAuthServiceServer
	svc Service
}

func NewAuthServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
