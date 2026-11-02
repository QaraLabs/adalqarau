package auth_test

import (
	"context"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	authservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/stretchr/testify/assert"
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

// assertFailure checks an application error's reason, or the error text for
// failures that are not application errors.
func assertFailure(t *testing.T, err error, reason apperror.Reason, text string) {
	t.Helper()
	if reason == "" {
		assert.Contains(t, err.Error(), text)
		return
	}
	var appErr *apperror.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, reason, appErr.Reason())
}
