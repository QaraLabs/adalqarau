package auth

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
)

type Service interface {
	Login(ctx context.Context, user models.User) (models.Token, models.User, error)
	Register(ctx context.Context, user models.User) (models.Token, error)
	ValidateToken(ctx context.Context, tokenString string) (bool, models.User, int64, error)
	RefreshToken(ctx context.Context, oldRefreshToken string) (models.Token, models.User, error)
	SetUserRoles(
		ctx context.Context,
		username string,
		roles models.UserRoles,
	) (models.UserRoles, error)
}

type Implementation struct {
	pb.UnimplementedAuthServiceServer
	svc Service
}

func NewAuthServiceServer(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
