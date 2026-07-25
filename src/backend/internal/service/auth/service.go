package auth

import (
	"context"
	"fmt"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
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

type e2eRepository interface {
	GetE2EPrincipalByAppUserID(context.Context, int32) (authmodel.E2EPrincipal, error)
	GetE2EPrincipalByUsername(context.Context, string) (authmodel.E2EPrincipal, error)
	GetE2EPrincipalByAuthulaUserID(context.Context, string) (authmodel.E2EPrincipal, error)
	GetE2ESessionPrincipal(context.Context, string) (authmodel.E2ESessionPrincipal, error)
}

type Service struct {
	repository              Repository
	googleUsers             googleUserRepository
	e2e                     e2eRepository
	protectedE2EPrincipalID int32
}

func NewAuthService(repository Repository, protectedE2EPrincipalID int32) *Service {
	googleUsers, _ := repository.(googleUserRepository)
	e2e, _ := repository.(e2eRepository)
	return &Service{repository: repository, googleUsers: googleUsers, e2e: e2e, protectedE2EPrincipalID: protectedE2EPrincipalID}
}

func (s *Service) ensureMutableUser(user authmodel.User) error {
	if user.Provider != authmodel.ProviderE2E &&
		(s.protectedE2EPrincipalID <= 0 || user.ID != s.protectedE2EPrincipalID) {
		return nil
	}
	return human_error.BadRequest(
		fmt.Errorf("dedicated e2e principal %d is immutable", user.ID),
		"Выделенного E2E-пользователя нельзя изменять через управление пользователями",
	)
}
