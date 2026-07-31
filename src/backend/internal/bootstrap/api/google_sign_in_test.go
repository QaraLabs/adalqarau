package api

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/api/idtoken"
)

func TestGoogleAuthenticatorRejectsInvalidCredential(t *testing.T) {
	t.Parallel()

	authenticator := &googleAuthenticator{
		clientID: "client-id",
		validate: func(context.Context, string, string) (*idtoken.Payload, error) {
			return nil, errors.New("invalid token")
		},
	}

	_, _, err := authenticator.SignIn(context.Background(), "invalid")
	require.ErrorIs(t, err, errInvalidGoogleCredential)
}

func TestGoogleIdentityFromPayload(t *testing.T) {
	t.Parallel()

	identity, err := googleIdentityFromPayload(&idtoken.Payload{
		Subject: "google-subject",
		Claims: map[string]any{
			"email":          "analyst@example.com",
			"email_verified": true,
			"name":           "Analyst",
			"picture":        "https://example.com/avatar.png",
		},
	})
	require.NoError(t, err)
	require.Equal(t, "google-subject", identity.Subject)
	require.Equal(t, "analyst@example.com", identity.Email)
	require.Equal(t, "Analyst", identity.Name)
	require.NotNil(t, identity.Picture)

	_, err = googleIdentityFromPayload(&idtoken.Payload{
		Subject: "google-subject",
		Claims: map[string]any{
			"email":          "analyst@example.com",
			"email_verified": false,
		},
	})
	require.ErrorIs(t, err, errInvalidGoogleCredential)
}
