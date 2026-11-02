package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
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

type GoogleUserRepository interface {
	UpsertGoogleUser(context.Context, authmodel.User) (authmodel.User, error)
}

type Dependencies struct {
	Repository  Repository
	GoogleUsers GoogleUserRepository
	AdminEmail  string
}

type Service struct {
	repository  Repository
	googleUsers GoogleUserRepository
	adminEmail  string
}

func NewAuthService(dependencies Dependencies) (*Service, error) {
	if dependencies.Repository == nil {
		return nil, fmt.Errorf("auth.NewAuthService: repository is required")
	}
	if dependencies.GoogleUsers == nil {
		return nil, fmt.Errorf("auth.NewAuthService: google user repository is required")
	}
	return &Service{
		repository:  dependencies.Repository,
		googleUsers: dependencies.GoogleUsers,
		adminEmail:  strings.TrimSpace(dependencies.AdminEmail),
	}, nil
}

func (s *Service) getUserByUsername(ctx context.Context, username string) (authmodel.User, error) {
	const op = "auth.Service.getUserByUsername"
	user, err := s.repository.GetUserByUsername(ctx, username)
	if errors.Is(err, authmodel.ErrUserNotFound) {
		return authmodel.User{}, apperror.Unauthorized(fmt.Errorf("%s: %w", op, err), apperror.ReasonUserNotFound)
	}
	if err != nil {
		return authmodel.User{}, fmt.Errorf("%s: %w", op, err)
	}
	if !isSupportedAuthProvider(user.Provider) {
		return authmodel.User{}, apperror.Unauthorized(fmt.Errorf("%s: legacy user provider %q is not supported", op, user.Provider), apperror.ReasonUserNotFound)
	}
	return user, nil
}

func supportedUsers(users []authmodel.User) []authmodel.User {
	result := make([]authmodel.User, 0, len(users))
	for _, user := range users {
		if isSupportedAuthProvider(user.Provider) {
			result = append(result, user)
		}
	}
	return result
}

func isSupportedAuthProvider(provider string) bool {
	provider = strings.TrimSpace(provider)
	return provider == "" || provider == authmodel.ProviderGoogle
}

func (s *Service) ensureMutableUser(authmodel.User) error {
	return nil
}

func (s *Service) ensureCanManageUser(ctx context.Context, target authmodel.User) error {
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return apperror.AccessDenied(err, apperror.ReasonAdminRightsRequired)
	}
	if contextInfo.Roles.IsAdmin() {
		return nil
	}
	if contextInfo.UserID == target.ID && s.adminEmail != "" &&
		strings.EqualFold(target.GoogleEmail, s.adminEmail) {
		return nil
	}
	return apperror.AccessDenied(nil, apperror.ReasonAdminRightsRequired)
}

func (s *Service) ensureCanAttemptManageUser(ctx context.Context) error {
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return apperror.AccessDenied(err, apperror.ReasonAdminRightsRequired)
	}
	if contextInfo.Roles.IsAdmin() || s.adminEmail != "" {
		return nil
	}
	return apperror.AccessDenied(nil, apperror.ReasonAdminRightsRequired)
}

func (s *Service) canManageUser(ctx context.Context, target authmodel.User) bool {
	return s.ensureCanManageUser(ctx, target) == nil
}
