package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"
)

func (s *Service) createUser(ctx context.Context, user authmodel.User) error {
	const op = "auth.Service.createUser"

	roleIDs := lo.Map(user.Roles, func(role authmodel.UserRole, _ int) int32 {
		return int32(role)
	})
	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(authmodel.UserRoleUser)}
	}

	if err := s.queries.CreateUser(ctx, db.CreateUserParams{
		Username: user.Username,
		Password: user.Password,
		RegionID: user.Regions.ToInt32s(),
		Name:     &user.Name,
		RoleIds:  roleIDs,
	}); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) UpsertGoogleUser(
	ctx context.Context,
	subject string,
	email string,
	name string,
) (authmodel.Token, authmodel.User, error) {
	const op = "auth.Service.UpsertGoogleUser"

	user := authmodel.User{
		Provider:    authmodel.ProviderGoogle,
		GoogleSub:   subject,
		GoogleEmail: email,
		Name:        strings.TrimSpace(name),
		Regions:     region.AllConcreteRegions(),
		Roles:       authmodel.UserRoles{authmodel.UserRoleViewer},
	}
	user.NormalizeGoogleIdentity()
	if user.GoogleSub == "" || user.GoogleEmail == "" {
		return authmodel.Token{}, authmodel.User{}, fmt.Errorf("%s: missing google identity", op)
	}
	if user.Name == "" {
		user.Name = user.GoogleEmail
	}

	roleIDs := lo.Map(user.Roles, func(role authmodel.UserRole, _ int) int32 {
		return int32(role)
	})
	googleSub := user.GoogleSub
	googleEmail := user.GoogleEmail
	row, err := s.queries.UpsertGoogleUser(ctx, db.UpsertGoogleUserParams{
		Username:    user.Username,
		GoogleSub:   &googleSub,
		GoogleEmail: &googleEmail,
		RegionID:    user.Regions.ToInt32s(),
		Name:        &user.Name,
		RoleIds:     roleIDs,
	})
	if err != nil {
		return authmodel.Token{}, authmodel.User{}, fmt.Errorf("%s: %w", op, err)
	}

	savedUser := userFromUpsertGoogleUserRow(row)
	token, err := s.issueTokenPair(ctx, savedUser)
	if err != nil {
		return authmodel.Token{}, authmodel.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return token, savedUser, nil
}

func (s *Service) deleteUser(ctx context.Context, userID int32) error {
	const op = "auth.Service.deleteUser"

	rowsAffected, err := s.queries.DeleteUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("%s: exec failed: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: user not found", op)
	}

	return nil
}

func (s *Service) getAllUsers(ctx context.Context) ([]authmodel.User, error) {
	const op = "auth.Service.getAllUsers"

	rows, err := s.queries.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}

	users := make([]authmodel.User, 0, len(rows))
	for _, row := range rows {
		user := userFromListUsersRow(row)
		if isSupportedAuthProvider(user.Provider) {
			users = append(users, user)
		}
	}

	return users, nil
}

func (s *Service) getUserByUsername(
	ctx context.Context,
	username string,
) (authmodel.User, error) {
	const op = "auth.Service.getUserByUsername"

	row, err := s.queries.GetAuthUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return authmodel.User{}, human_error.Unauthorized(
				fmt.Errorf("%s: %w", op, err),
				human_error.MsgUserNotFound,
			)
		}
		return authmodel.User{}, fmt.Errorf("%s: query failed: %w", op, err)
	}

	user := userFromAuthUserRow(row)
	if !isSupportedAuthProvider(user.Provider) {
		return authmodel.User{}, human_error.Unauthorized(
			fmt.Errorf("%s: legacy user provider %q is not supported", op, user.Provider),
			human_error.MsgUserNotFound,
		)
	}

	return user, nil
}

func (s *Service) searchUsers(
	ctx context.Context,
	search string,
	role authmodel.UserRole,
) ([]authmodel.User, error) {
	const op = "auth.Service.searchUsers"

	rows, err := s.queries.SearchUsers(ctx, db.SearchUsersParams{
		Search: search,
		RoleID: int32(role),
	})
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}

	users := make([]authmodel.User, 0, len(rows))
	for _, row := range rows {
		user := userFromSearchUsersRow(row)
		if isSupportedAuthProvider(user.Provider) {
			users = append(users, user)
		}
	}

	return users, nil
}

func (s *Service) updateUserName(ctx context.Context, userID int32, name string) error {
	const op = "auth.Service.updateUserName"

	if name == "" {
		return fmt.Errorf("%s: name cannot be empty", op)
	}

	if err := s.queries.UpdateUserName(ctx, db.UpdateUserNameParams{
		ID:   userID,
		Name: &name,
	}); err != nil {
		return fmt.Errorf("%s: failed to update name for user %d: %w", op, userID, err)
	}

	return nil
}

func (s *Service) updateUserPassword(
	ctx context.Context,
	userID int32,
	passwordHash string,
) error {
	const op = "auth.Service.updateUserPassword"

	if err := s.queries.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		Password: passwordHash,
		ID:       userID,
	}); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) updateUserRegions(
	ctx context.Context,
	userID int32,
	regions region.Regions,
) error {
	const op = "auth.Service.updateUserRegions"

	if err := s.queries.UpdateUserRegions(ctx, db.UpdateUserRegionsParams{
		ID:       userID,
		RegionID: regions.ToInt32s(),
	}); err != nil {
		return fmt.Errorf("%s: failed to update regions for user %d: %w", op, userID, err)
	}

	return nil
}

func (s *Service) userExists(ctx context.Context, username string) (bool, error) {
	const op = "auth.Service.userExists"

	exists, err := s.queries.UserExists(ctx, username)
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return exists, nil
}

func (s *Service) setUserRoles(
	ctx context.Context,
	userID int32,
	roles authmodel.UserRoles,
) error {
	const op = "auth.Service.setUserRoles"

	roleIDs := lo.Map(roles, func(role authmodel.UserRole, _ int) int32 {
		return int32(role)
	})
	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(authmodel.UserRoleUser)}
	}

	if err := s.queries.SetUserRoles(ctx, db.SetUserRolesParams{
		ID:      userID,
		RoleIds: roleIDs,
	}); err != nil {
		return fmt.Errorf("%s: failed to set roles for user %d: %w", op, userID, err)
	}

	return nil
}

func userFromAuthUserRow(row db.GetAuthUserByUsernameRow) authmodel.User {
	return authmodel.User{
		ID:                row.ID,
		Username:          row.Username,
		Password:          row.Password,
		Provider:          providerOrDefault(row.Provider),
		GoogleSub:         stringOrEmpty(row.GoogleSub),
		GoogleEmail:       stringOrEmpty(row.GoogleEmail),
		Regions:           region.FromInt32s(row.RegionID),
		Name:              lo.FromPtr(row.Name),
		Roles:             rolesFromInt32s(row.RoleIds),
		TelegramConnected: row.TelegramID != nil,
	}
}

func userFromListUsersRow(row db.ListUsersRow) authmodel.User {
	return authmodel.User{
		ID:                row.ID,
		Username:          row.Username,
		Password:          row.Password,
		Provider:          providerOrDefault(row.Provider),
		GoogleSub:         stringOrEmpty(row.GoogleSub),
		GoogleEmail:       stringOrEmpty(row.GoogleEmail),
		Regions:           region.FromInt32s(row.RegionID),
		Name:              lo.FromPtr(row.Name),
		Roles:             rolesFromInt32s(row.RoleIds),
		TelegramConnected: row.TelegramID != nil,
	}
}

func userFromSearchUsersRow(row db.SearchUsersRow) authmodel.User {
	return authmodel.User{
		ID:                row.ID,
		Username:          row.Username,
		Password:          row.Password,
		Provider:          providerOrDefault(row.Provider),
		GoogleSub:         stringOrEmpty(row.GoogleSub),
		GoogleEmail:       stringOrEmpty(row.GoogleEmail),
		Regions:           region.FromInt32s(row.RegionID),
		Name:              lo.FromPtr(row.Name),
		Roles:             rolesFromInt32s(row.RoleIds),
		TelegramConnected: row.TelegramID != nil,
	}
}

func userFromUpsertGoogleUserRow(row db.UpsertGoogleUserRow) authmodel.User {
	return authmodel.User{
		ID:                row.ID,
		Username:          row.Username,
		Password:          row.Password,
		Provider:          providerOrDefault(row.Provider),
		GoogleSub:         stringOrEmpty(row.GoogleSub),
		GoogleEmail:       stringOrEmpty(row.GoogleEmail),
		Regions:           region.FromInt32s(row.RegionID),
		Name:              lo.FromPtr(row.Name),
		Roles:             rolesFromInt32s(row.RoleIds),
		TelegramConnected: row.TelegramID != nil,
	}
}

func rolesFromInt32s(roleIDs []int32) authmodel.UserRoles {
	roles := authmodel.UserRoles(lo.Map(roleIDs, func(roleID int32, _ int) authmodel.UserRole {
		return authmodel.UserRole(roleID)
	}))
	if len(roles) == 0 {
		return authmodel.UserRoles{authmodel.UserRoleUser}
	}

	return roles
}

func providerOrDefault(provider string) string {
	return strings.TrimSpace(provider)
}

func stringOrEmpty(value *string) string {
	return lo.FromPtr(value)
}

func isSupportedAuthProvider(provider string) bool {
	provider = strings.TrimSpace(provider)
	return provider == "" || provider == authmodel.ProviderGoogle
}
