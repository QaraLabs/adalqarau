package auth

import (
	"context"
	"fmt"
	"strings"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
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
	stored, err := s.googleUsers.UpsertGoogleUser(ctx, user)
	if err != nil {
		return authmodel.User{}, fmt.Errorf("%s: %w", op, err)
	}
	return stored, nil
}
