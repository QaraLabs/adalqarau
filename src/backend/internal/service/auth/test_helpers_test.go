package auth_test

import (
	"context"
	"testing"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	authservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/stretchr/testify/require"
)

type googleUsersStub struct{}

func (googleUsersStub) UpsertGoogleUser(_ context.Context, user authmodel.User) (authmodel.User, error) {
	return user, nil
}

func newAuthService(t *testing.T, repository authservice.Repository, adminEmail ...string) *authservice.Service {
	t.Helper()
	email := ""
	if len(adminEmail) > 0 {
		email = adminEmail[0]
	}
	service, err := authservice.NewAuthService(authservice.Dependencies{
		Repository: repository, GoogleUsers: googleUsersStub{}, AdminEmail: email,
	})
	require.NoError(t, err)
	return service
}
