package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/auth"
	"github.com/DACA-Project/daca-api/internal/models"
)

type Service interface {
	Login(ctx context.Context, user models.User) (models.Token, models.User, error)
	Register(ctx context.Context, user models.User) (models.Token, error)
	ValidateToken(ctx context.Context, tokenString string) (bool, models.User, int64, error)
	RefreshToken(ctx context.Context, oldRefreshToken string) (models.Token, models.User, error)
}

type Implementation struct {
	pb.UnimplementedAuthServiceServer
	svc Service
}

func NewAuthServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
