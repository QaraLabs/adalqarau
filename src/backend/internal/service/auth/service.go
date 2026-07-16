package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

type Queries interface {
	DeleteUser(context.Context, int32) (int64, error)
	GetAuthUserByUsername(context.Context, string) (db.GetAuthUserByUsernameRow, error)
	GetE2ECredentialByAppUserID(context.Context, int32) (db.GetE2ECredentialByAppUserIDRow, error)
	GetE2ECredentialByAuthulaUserID(context.Context, string) (db.GetE2ECredentialByAuthulaUserIDRow, error)
	GetE2ECredentialByUsername(context.Context, string) (db.GetE2ECredentialByUsernameRow, error)
	GetE2ESessionPrincipal(context.Context, string) (db.GetE2ESessionPrincipalRow, error)
	ListUsers(context.Context) ([]db.ListUsersRow, error)
	SearchUsers(context.Context, db.SearchUsersParams) ([]db.SearchUsersRow, error)
	SetUserRoles(context.Context, db.SetUserRolesParams) error
	UpdateUserName(context.Context, db.UpdateUserNameParams) error
	UpdateUserRegions(context.Context, db.UpdateUserRegionsParams) error
	UpsertGoogleUser(context.Context, db.UpsertGoogleUserParams) (db.UpsertGoogleUserRow, error)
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

type Service struct {
	queries                 Queries
	protectedE2EPrincipalID int32
}

func NewAuthService(queries Queries, protectedE2EPrincipalID int32) *Service {
	return &Service{
		queries:                 queries,
		protectedE2EPrincipalID: protectedE2EPrincipalID,
	}
}
