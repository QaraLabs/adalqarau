package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (s *Service) UpsertGoogleUser(ctx context.Context, subject, email, name string) (authmodel.User, error) {
	const op = "auth.Service.UpsertGoogleUser"
	user := authmodel.User{Provider: authmodel.ProviderGoogle, GoogleSub: subject, GoogleEmail: email,
		Name: strings.TrimSpace(name), Regions: region.AllConcreteRegions(), Roles: authmodel.UserRoles{authmodel.UserRoleViewer}}
	user.NormalizeGoogleIdentity()
	if user.GoogleSub == "" || user.GoogleEmail == "" {
		return authmodel.User{}, fmt.Errorf("%s: missing google identity", op)
	}
	if user.Name == "" {
		user.Name = user.GoogleEmail
	}
	if s.googleUsers == nil {
		return authmodel.User{}, fmt.Errorf("%s: repository is unavailable", op)
	}
	stored, err := s.googleUsers.UpsertGoogleUser(ctx, user)
	if err != nil {
		return authmodel.User{}, fmt.Errorf("%s: %w", op, err)
	}
	return stored, nil
}

func (s *Service) deleteUser(ctx context.Context, userID int32) error {
	if err := s.repository.DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("auth.Service.deleteUser: %w", err)
	}
	return nil
}

func (s *Service) getAllUsers(ctx context.Context) ([]authmodel.User, error) {
	users, err := s.repository.GetAllUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth.Service.getAllUsers: %w", err)
	}
	result := make([]authmodel.User, 0, len(users))
	for _, user := range users {
		if isSupportedAuthProvider(user.Provider) {
			result = append(result, user)
		}
	}
	return result, nil
}

func (s *Service) getUserByUsername(ctx context.Context, username string) (authmodel.User, error) {
	const op = "auth.Service.getUserByUsername"
	user, err := s.repository.GetUserByUsername(ctx, username)
	if errors.Is(err, authmodel.ErrUserNotFound) {
		return authmodel.User{}, human_error.Unauthorized(fmt.Errorf("%s: %w", op, err), human_error.MsgUserNotFound)
	}
	if err != nil {
		return authmodel.User{}, fmt.Errorf("%s: %w", op, err)
	}
	if !isSupportedAuthProvider(user.Provider) {
		return authmodel.User{}, human_error.Unauthorized(fmt.Errorf("%s: legacy user provider %q is not supported", op, user.Provider), human_error.MsgUserNotFound)
	}
	return user, nil
}

func (s *Service) searchUsers(ctx context.Context, search string, role authmodel.UserRole) ([]authmodel.User, error) {
	users, err := s.repository.SearchUsers(ctx, search, role)
	if err != nil {
		return nil, fmt.Errorf("auth.Service.searchUsers: %w", err)
	}
	result := make([]authmodel.User, 0, len(users))
	for _, user := range users {
		if isSupportedAuthProvider(user.Provider) {
			result = append(result, user)
		}
	}
	return result, nil
}

func (s *Service) updateUserName(ctx context.Context, userID int32, name string) error {
	if name == "" {
		return fmt.Errorf("auth.Service.updateUserName: name cannot be empty")
	}
	if err := s.repository.UpdateUserName(ctx, userID, name); err != nil {
		return fmt.Errorf("auth.Service.updateUserName: %w", err)
	}
	return nil
}

func (s *Service) updateUserRegions(ctx context.Context, userID int32, regions region.Regions) error {
	if err := s.repository.UpdateUserRegions(ctx, userID, regions); err != nil {
		return fmt.Errorf("auth.Service.updateUserRegions: %w", err)
	}
	return nil
}

func (s *Service) setUserRoles(ctx context.Context, userID int32, roles authmodel.UserRoles) error {
	if len(roles) == 0 {
		roles = authmodel.UserRoles{authmodel.UserRoleUser}
	}
	if err := s.repository.SetUserRoles(ctx, userID, roles); err != nil {
		return fmt.Errorf("auth.Service.setUserRoles: %w", err)
	}
	return nil
}

func isSupportedAuthProvider(provider string) bool {
	provider = strings.TrimSpace(provider)
	return provider == "" || provider == authmodel.ProviderGoogle || provider == authmodel.ProviderE2E
}
