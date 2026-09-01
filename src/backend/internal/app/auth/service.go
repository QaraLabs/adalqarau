package auth

import (
	"context"

	modelauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1/authv1connect"
)

type service interface {
	DeleteUser(context.Context, string) error
	GetCurrentUser(context.Context) (modelauth.User, bool, error)
	GetUsers(context.Context) ([]modelauth.User, error)
	SearchUsers(context.Context, string, modelauth.UserRole) ([]modelauth.User, error)
	SetUserRegions(context.Context, string, region.Regions) (region.Regions, error)
	SetUserRoles(context.Context, string, modelauth.UserRoles) (modelauth.UserRoles, error)
	UpdateUserName(context.Context, string, string) (string, error)
	UpdateUserRegions(context.Context, string, region.Regions) (region.Regions, error)
}

type Implementation struct {
	svc service
}

var _ authv1connect.AuthServiceHandler = (*Implementation)(nil)

func NewAuthServiceServer(svc service) *Implementation {
	return &Implementation{svc: svc}
}
