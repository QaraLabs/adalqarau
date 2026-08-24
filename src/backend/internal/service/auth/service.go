package auth

import (
	"context"
	"strings"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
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

type Service struct {
	repository  Repository
	googleUsers googleUserRepository
	adminEmail  string
}

func NewAuthService(repository Repository, adminEmails ...string) *Service {
	googleUsers, _ := repository.(googleUserRepository)
	var adminEmail string
	if len(adminEmails) > 0 {
		adminEmail = strings.TrimSpace(adminEmails[0])
	}
	return &Service{
		repository:  repository,
		googleUsers: googleUsers,
		adminEmail:  adminEmail,
	}
}

func (s *Service) ensureMutableUser(authmodel.User) error {
	return nil
}

func (s *Service) ensureCanManageUser(ctx context.Context, target authmodel.User) error {
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(err, human_error.MsgAccessDeniedAdminRightsRequired)
	}
	if contextInfo.Roles.IsAdmin() {
		return nil
	}
	if contextInfo.UserID == target.ID && s.adminEmail != "" &&
		strings.EqualFold(target.GoogleEmail, s.adminEmail) {
		return nil
	}
	return human_error.AccessDenied(nil, human_error.MsgAccessDeniedAdminRightsRequired)
}

func (s *Service) ensureCanAttemptManageUser(ctx context.Context) error {
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(err, human_error.MsgAccessDeniedAdminRightsRequired)
	}
	if contextInfo.Roles.IsAdmin() || s.adminEmail != "" {
		return nil
	}
	return human_error.AccessDenied(nil, human_error.MsgAccessDeniedAdminRightsRequired)
}

func (s *Service) canManageUser(ctx context.Context, target authmodel.User) bool {
	return s.ensureCanManageUser(ctx, target) == nil
}
