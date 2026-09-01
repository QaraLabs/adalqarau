package auth_test

import (
	"context"
	"testing"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	authservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordingGoogleUsers struct {
	user authmodel.User
}

func (r *recordingGoogleUsers) UpsertGoogleUser(_ context.Context, user authmodel.User) (authmodel.User, error) {
	r.user = user
	return user, nil
}

func TestNewAuthServiceValidatesRequiredDependencies(t *testing.T) {
	t.Parallel()

	service, err := authservice.NewAuthService(authservice.Dependencies{})
	require.Error(t, err)
	assert.Nil(t, service)
	assert.Contains(t, err.Error(), "repository is required")

	repository := mocks.NewRepositoryMock(minimock.NewController(t))
	service, err = authservice.NewAuthService(authservice.Dependencies{Repository: repository})
	require.Error(t, err)
	assert.Nil(t, service)
	assert.Contains(t, err.Error(), "google user repository is required")
}

func TestAuthServiceUsesExplicitGoogleUserRepository(t *testing.T) {
	t.Parallel()
	repository := mocks.NewRepositoryMock(minimock.NewController(t))
	googleUsers := &recordingGoogleUsers{}
	service, err := authservice.NewAuthService(authservice.Dependencies{
		Repository: repository, GoogleUsers: googleUsers,
	})
	require.NoError(t, err)

	stored, err := service.UpsertGoogleUser(t.Context(), "google-sub", "person@example.com", "Person")
	require.NoError(t, err)
	assert.Equal(t, "google-sub", stored.GoogleSub)
	assert.Equal(t, stored, googleUsers.user)
}
