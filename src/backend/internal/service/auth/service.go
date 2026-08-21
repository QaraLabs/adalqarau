package auth

import (
	"context"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	GetUserByUsername(context.Context, string) (authmodel.User, error)
	GetAllUsers(context.Context) ([]authmodel.User, error)
	SearchUsers(context.Context, string, authmodel.UserRole) ([]authmodel.User, error)
	SetUserRoles(context.Context, int32, authmodel.UserRoles) error
	UpdateUserRegions(context.Context, int32, region.Regions) error
	UpdateUserName(context.Context, int32, string) error
	DeleteUser(context.Context, int32) error
}

type googleUserRepository interface {
	UpsertGoogleUser(context.Context, authmodel.User) (authmodel.User, error)
}

type Service struct {
	repository  Repository
	googleUsers googleUserRepository
}

func NewAuthService(repository Repository) *Service {
	googleUsers, _ := repository.(googleUserRepository)
	return &Service{repository: repository, googleUsers: googleUsers}
}

func (s *Service) ensureMutableUser(authmodel.User) error {
	return nil
}
