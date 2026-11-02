package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

type Store struct {
	queries Queries
}

func NewStore(queries Queries) *Store {
	return &Store{queries: queries}
}

func (r *Store) UpsertGoogleUser(ctx context.Context, user authmodel.User) (authmodel.User, error) {
	roleIDs := rolesToInt32s(user.Roles)
	googleSub := user.GoogleSub
	googleEmail := user.GoogleEmail
	row, err := r.queries.UpsertGoogleUser(ctx, db.UpsertGoogleUserParams{
		Username: user.Username, Provider: authmodel.ProviderGoogle,
		GoogleSub: &googleSub, GoogleEmail: &googleEmail, RegionID: user.Regions.ToInt32s(),
		Name: &user.Name, RoleIds: roleIDs,
	})
	if err != nil {
		return authmodel.User{}, fmt.Errorf("upsert google user: %w", err)
	}
	return userFromRow(db.ListUsersRow(row)), nil
}

func (r *Store) DeleteUser(ctx context.Context, userID int32) error {
	rowsAffected, err := r.queries.DeleteUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if rowsAffected == 0 {
		return authmodel.ErrUserNotFound
	}
	return nil
}

func (r *Store) GetAllUsers(ctx context.Context) ([]authmodel.User, error) {
	rows, err := r.queries.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all users: %w", err)
	}
	users := make([]authmodel.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, userFromRow(row))
	}
	return users, nil
}

func (r *Store) GetUserByUsername(ctx context.Context, username string) (authmodel.User, error) {
	row, err := r.queries.GetAuthUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return authmodel.User{}, authmodel.ErrUserNotFound
	}
	if err != nil {
		return authmodel.User{}, fmt.Errorf("get user by username: %w", err)
	}
	return userFromRow(db.ListUsersRow(row)), nil
}

func (r *Store) SearchUsers(ctx context.Context, search string, role authmodel.UserRole) ([]authmodel.User, error) {
	rows, err := r.queries.SearchUsers(ctx, db.SearchUsersParams{Search: search, RoleID: int32(role)})
	if err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}
	users := make([]authmodel.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, userFromRow(db.ListUsersRow(row)))
	}
	return users, nil
}

func (r *Store) UpdateUserName(ctx context.Context, userID int32, name string) error {
	if err := r.queries.UpdateUserName(ctx, db.UpdateUserNameParams{ID: userID, Name: &name}); err != nil {
		return fmt.Errorf("update user name: %w", err)
	}
	return nil
}

func (r *Store) UpdateUserRegions(ctx context.Context, userID int32, regions region.Regions) error {
	if err := r.queries.UpdateUserRegions(ctx, db.UpdateUserRegionsParams{ID: userID, RegionID: regions.ToInt32s()}); err != nil {
		return fmt.Errorf("update user regions: %w", err)
	}
	return nil
}

func (r *Store) SetUserRoles(ctx context.Context, userID int32, roles authmodel.UserRoles) error {
	roleIDs := rolesToInt32s(roles)
	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(authmodel.UserRoleUser)}
	}
	if err := r.queries.SetUserRoles(ctx, db.SetUserRolesParams{ID: userID, RoleIds: roleIDs}); err != nil {
		return fmt.Errorf("set user roles: %w", err)
	}
	return nil
}

// userFromRow maps the column list every users query selects. sqlc emits a row
// type per query, so the others convert to this one, which stops compiling if a
// query's columns drift.
func userFromRow(row db.ListUsersRow) authmodel.User {
	return authmodel.User{ID: row.ID, Username: row.Username, Provider: strings.TrimSpace(row.Provider),
		GoogleSub: lo.FromPtr(row.GoogleSub), GoogleEmail: lo.FromPtr(row.GoogleEmail), Regions: region.FromInt32s(row.RegionID),
		Name: lo.FromPtr(row.Name), Roles: rolesFromInt32s(row.RoleIds), TelegramConnected: row.TelegramID != nil}
}
func rolesFromInt32s(ids []int32) authmodel.UserRoles {
	roles := lo.Map(ids, func(id int32, _ int) authmodel.UserRole { return authmodel.UserRole(id) })
	if len(roles) == 0 {
		return authmodel.UserRoles{authmodel.UserRoleUser}
	}
	return roles
}
func rolesToInt32s(roles authmodel.UserRoles) []int32 {
	return lo.Map(roles, func(role authmodel.UserRole, _ int) int32 { return int32(role) })
}
