package auth

import (
	"context"
	"errors"
	"strings"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

func (s *Service) UpsertGoogleUser(ctx context.Context, subject, email, name string) (authmodel.User, error) {
	user := authmodel.User{Provider: authmodel.ProviderGoogle, GoogleSub: subject, GoogleEmail: email,
		Name: strings.TrimSpace(name), Regions: region.AllConcreteRegions(), Roles: authmodel.UserRoles{authmodel.UserRoleViewer}}
	user.NormalizeGoogleIdentity()
	if user.GoogleSub == "" || user.GoogleEmail == "" {
		return authmodel.User{}, errors.New("missing google identity")
	}
	if user.Name == "" {
		user.Name = user.GoogleEmail
	}
	stored, err := s.googleUsers.UpsertGoogleUser(ctx, user)
	if err != nil {
		return authmodel.User{}, err
	}
	return stored, nil
}
