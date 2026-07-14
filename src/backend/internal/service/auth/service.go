package auth

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type Queries interface {
	DeleteUser(context.Context, int32) (int64, error)
	GetAuthUserByUsername(context.Context, string) (db.GetAuthUserByUsernameRow, error)
	ListUsers(context.Context) ([]db.ListUsersRow, error)
	SearchUsers(context.Context, db.SearchUsersParams) ([]db.SearchUsersRow, error)
	SetUserRoles(context.Context, db.SetUserRolesParams) error
	UpdateUserName(context.Context, db.UpdateUserNameParams) error
	UpdateUserRegions(context.Context, db.UpdateUserRegionsParams) error
	UpsertGoogleUser(context.Context, db.UpsertGoogleUserParams) (db.UpsertGoogleUserRow, error)
}

type Service struct {
	queries Queries
}

func NewAuthService(queries Queries) *Service {
	return &Service{
		queries: queries,
	}
}
