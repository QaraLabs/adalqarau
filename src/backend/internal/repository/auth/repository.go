package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) UpsertGoogleUser(ctx context.Context, user authmodel.User) (authmodel.User, error) {
	roleIDs := rolesToInt32s(user.Roles)
	googleSub := user.GoogleSub
	googleEmail := user.GoogleEmail
	row, err := r.queries.UpsertGoogleUser(ctx, db.UpsertGoogleUserParams{
		Username: user.Username, Provider: authmodel.ProviderGoogle,
		GoogleSub: &googleSub, GoogleEmail: &googleEmail, RegionID: user.Regions.ToInt32s(),
		Name: &user.Name, RoleIds: roleIDs,
	})
	if err != nil {
		return authmodel.User{}, fmt.Errorf("auth.Repository.UpsertGoogleUser: %w", err)
	}
	return userFromUpsertGoogleUserRow(row), nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID int32) error {
	rowsAffected, err := r.queries.DeleteUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("auth.Repository.DeleteUser: %w", err)
	}
	if rowsAffected == 0 {
		return authmodel.ErrUserNotFound
	}
	return nil
}

func (r *Repository) GetAllUsers(ctx context.Context) ([]authmodel.User, error) {
	rows, err := r.queries.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth.Repository.GetAllUsers: %w", err)
	}
	users := make([]authmodel.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, userFromListUsersRow(row))
	}
	return users, nil
}

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (authmodel.User, error) {
	row, err := r.queries.GetAuthUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return authmodel.User{}, authmodel.ErrUserNotFound
	}
	if err != nil {
		return authmodel.User{}, fmt.Errorf("auth.Repository.GetUserByUsername: %w", err)
	}
	return userFromAuthUserRow(row), nil
}

func (r *Repository) SearchUsers(ctx context.Context, search string, role authmodel.UserRole) ([]authmodel.User, error) {
	rows, err := r.queries.SearchUsers(ctx, db.SearchUsersParams{Search: search, RoleID: int32(role)})
	if err != nil {
		return nil, fmt.Errorf("auth.Repository.SearchUsers: %w", err)
	}
	users := make([]authmodel.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, userFromSearchUsersRow(row))
	}
	return users, nil
}

func (r *Repository) UpdateUserName(ctx context.Context, userID int32, name string) error {
	if err := r.queries.UpdateUserName(ctx, db.UpdateUserNameParams{ID: userID, Name: &name}); err != nil {
		return fmt.Errorf("auth.Repository.UpdateUserName: %w", err)
	}
	return nil
}

func (r *Repository) UpdateUserRegions(ctx context.Context, userID int32, regions region.Regions) error {
	if err := r.queries.UpdateUserRegions(ctx, db.UpdateUserRegionsParams{ID: userID, RegionID: regions.ToInt32s()}); err != nil {
		return fmt.Errorf("auth.Repository.UpdateUserRegions: %w", err)
	}
	return nil
}

func (r *Repository) SetUserRoles(ctx context.Context, userID int32, roles authmodel.UserRoles) error {
	roleIDs := rolesToInt32s(roles)
	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(authmodel.UserRoleUser)}
	}
	if err := r.queries.SetUserRoles(ctx, db.SetUserRolesParams{ID: userID, RoleIds: roleIDs}); err != nil {
		return fmt.Errorf("auth.Repository.SetUserRoles: %w", err)
	}
	return nil
}

func (r *Repository) GetE2EPrincipalByAppUserID(ctx context.Context, userID int32) (authmodel.E2EPrincipal, error) {
	row, err := r.queries.GetE2ECredentialByAppUserID(ctx, userID)
	if err != nil {
		return authmodel.E2EPrincipal{}, fmt.Errorf("auth.Repository.GetE2EPrincipalByAppUserID: %w", err)
	}
	return e2ePrincipalFromAppUserIDRow(row), nil
}

func (r *Repository) GetE2EPrincipalByUsername(ctx context.Context, username string) (authmodel.E2EPrincipal, error) {
	row, err := r.queries.GetE2ECredentialByUsername(ctx, username)
	if err != nil {
		return authmodel.E2EPrincipal{}, fmt.Errorf("auth.Repository.GetE2EPrincipalByUsername: %w", err)
	}
	return e2ePrincipalFromUsernameRow(row), nil
}

func (r *Repository) GetE2EPrincipalByAuthulaUserID(ctx context.Context, authulaUserID string) (authmodel.E2EPrincipal, error) {
	row, err := r.queries.GetE2ECredentialByAuthulaUserID(ctx, authulaUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return authmodel.E2EPrincipal{}, authmodel.ErrUserNotFound
	}
	if err != nil {
		return authmodel.E2EPrincipal{}, fmt.Errorf("auth.Repository.GetE2EPrincipalByAuthulaUserID: %w", err)
	}
	return e2ePrincipalFromAuthulaUserIDRow(row), nil
}

func (r *Repository) GetE2ESessionPrincipal(ctx context.Context, authulaSessionID string) (authmodel.E2ESessionPrincipal, error) {
	row, err := r.queries.GetE2ESessionPrincipal(ctx, authulaSessionID)
	if err != nil {
		return authmodel.E2ESessionPrincipal{}, fmt.Errorf("auth.Repository.GetE2ESessionPrincipal: %w", err)
	}
	if !row.RunID.Valid || !row.SessionExpiresAt.Valid {
		return authmodel.E2ESessionPrincipal{}, fmt.Errorf("e2e session provenance is incomplete")
	}
	return authmodel.E2ESessionPrincipal{
		E2EPrincipal: e2ePrincipalFromSessionRow(row), AuthulaSessionID: row.AuthulaSessionID,
		RunID: uuid.UUID(row.RunID.Bytes).String(), SessionCredentialVersion: row.SessionCredentialVersion,
		SessionExpiresAt: row.SessionExpiresAt.Time,
	}, nil
}

func userFromAuthUserRow(row db.GetAuthUserByUsernameRow) authmodel.User {
	return newUser(row.ID, row.Username, row.Provider, row.GoogleSub, row.GoogleEmail, row.RegionID, row.Name, row.RoleIds, row.TelegramID)
}
func userFromListUsersRow(row db.ListUsersRow) authmodel.User {
	return newUser(row.ID, row.Username, row.Provider, row.GoogleSub, row.GoogleEmail, row.RegionID, row.Name, row.RoleIds, row.TelegramID)
}
func userFromSearchUsersRow(row db.SearchUsersRow) authmodel.User {
	return newUser(row.ID, row.Username, row.Provider, row.GoogleSub, row.GoogleEmail, row.RegionID, row.Name, row.RoleIds, row.TelegramID)
}
func userFromUpsertGoogleUserRow(row db.UpsertGoogleUserRow) authmodel.User {
	return newUser(row.ID, row.Username, row.Provider, row.GoogleSub, row.GoogleEmail, row.RegionID, row.Name, row.RoleIds, row.TelegramID)
}

func newUser(id int32, username, provider string, googleSub, googleEmail *string, regionIDs []int32, name *string, roleIDs []int32, telegramID *int64) authmodel.User {
	return authmodel.User{ID: id, Username: username, Provider: strings.TrimSpace(provider),
		GoogleSub: lo.FromPtr(googleSub), GoogleEmail: lo.FromPtr(googleEmail), Regions: region.FromInt32s(regionIDs),
		Name: lo.FromPtr(name), Roles: rolesFromInt32s(roleIDs), TelegramConnected: telegramID != nil}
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
func e2eUser(id int32, username, provider string, googleSub, googleEmail *string, regionIDs []int32, name *string, roleIDs []int32, telegramID *int64) authmodel.User {
	return newUser(id, username, provider, googleSub, googleEmail, regionIDs, name, roleIDs, telegramID)
}
func e2ePrincipalFromAppUserIDRow(row db.GetE2ECredentialByAppUserIDRow) authmodel.E2EPrincipal {
	return authmodel.E2EPrincipal{User: e2eUser(row.ID, row.Username, row.Provider, row.GoogleSub, row.GoogleEmail, row.RegionID, row.Name, row.RoleIds, row.TelegramID), AuthulaUserID: row.AuthulaUserID, PasswordHash: row.PasswordHash, Enabled: row.Enabled, CredentialVersion: row.CredentialVersion}
}
func e2ePrincipalFromUsernameRow(row db.GetE2ECredentialByUsernameRow) authmodel.E2EPrincipal {
	return authmodel.E2EPrincipal{User: e2eUser(row.ID, row.Username, row.Provider, row.GoogleSub, row.GoogleEmail, row.RegionID, row.Name, row.RoleIds, row.TelegramID), AuthulaUserID: row.AuthulaUserID, PasswordHash: row.PasswordHash, Enabled: row.Enabled, CredentialVersion: row.CredentialVersion}
}
func e2ePrincipalFromAuthulaUserIDRow(row db.GetE2ECredentialByAuthulaUserIDRow) authmodel.E2EPrincipal {
	return authmodel.E2EPrincipal{User: e2eUser(row.ID, row.Username, row.Provider, row.GoogleSub, row.GoogleEmail, row.RegionID, row.Name, row.RoleIds, row.TelegramID), AuthulaUserID: row.AuthulaUserID, PasswordHash: row.PasswordHash, Enabled: row.Enabled, CredentialVersion: row.CredentialVersion}
}
func e2ePrincipalFromSessionRow(row db.GetE2ESessionPrincipalRow) authmodel.E2EPrincipal {
	return authmodel.E2EPrincipal{User: e2eUser(row.ID, row.Username, row.Provider, row.GoogleSub, row.GoogleEmail, row.RegionID, row.Name, row.RoleIds, row.TelegramID), AuthulaUserID: row.AuthulaUserID, PasswordHash: row.PasswordHash, Enabled: row.Enabled, CredentialVersion: row.CredentialVersion}
}
