package auth

import (
	"encoding/json"
	"testing"
	"time"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/stretchr/testify/require"
)

func validE2ESessionPrincipal(now time.Time) E2ESessionPrincipal {
	return E2ESessionPrincipal{
		E2EPrincipal: E2EPrincipal{
			User: authmodel.User{
				ID:       42,
				Username: "e2e.test",
				Provider: authmodel.ProviderE2E,
				Name:     E2EPrincipalName,
				Regions:  region.AllConcreteRegions(),
				Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
			},
			AuthulaUserID:     "authula-e2e-user",
			PasswordHash:      "password-hash",
			Enabled:           true,
			CredentialVersion: 7,
		},
		AuthulaSessionID:         "session-id",
		RunID:                    "5d1c2c86-8529-44f7-8213-209059756f84",
		SessionCredentialVersion: 7,
		SessionExpiresAt:         now.Add(time.Hour),
	}
}

func TestValidateE2ESessionPrincipal(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	principal := validE2ESessionPrincipal(now)

	err := ValidateE2ESessionPrincipal(
		principal,
		42,
		"authula-e2e-user",
		"session-id",
		now,
	)

	require.NoError(t, err)
}

func TestValidateE2ESessionPrincipalRejectsDrift(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	tests := map[string]func(*E2ESessionPrincipal){
		"username": func(principal *E2ESessionPrincipal) {
			principal.User.Username = "Google.User"
		},
		"provider": func(principal *E2ESessionPrincipal) {
			principal.User.Provider = authmodel.ProviderGoogle
		},
		"google identity": func(principal *E2ESessionPrincipal) {
			principal.User.GoogleSub = "google-sub"
		},
		"telegram": func(principal *E2ESessionPrincipal) {
			principal.User.TelegramConnected = true
		},
		"roles": func(principal *E2ESessionPrincipal) {
			principal.User.Roles = append(principal.User.Roles, authmodel.UserRoleViewer)
		},
		"regions": func(principal *E2ESessionPrincipal) {
			principal.User.Regions = principal.User.Regions[:len(principal.User.Regions)-1]
		},
		"credential version": func(principal *E2ESessionPrincipal) {
			principal.SessionCredentialVersion++
		},
		"expiration": func(principal *E2ESessionPrincipal) {
			principal.SessionExpiresAt = now
		},
		"run id": func(principal *E2ESessionPrincipal) {
			principal.RunID = "not-a-run-id"
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			principal := validE2ESessionPrincipal(now)
			mutate(&principal)
			err := ValidateE2ESessionPrincipal(
				principal,
				42,
				"authula-e2e-user",
				"session-id",
				now,
			)
			require.Error(t, err)
		})
	}
}

func TestIsMarkedE2EAuthulaMetadata(t *testing.T) {
	t.Parallel()

	require.True(t, IsMarkedE2EAuthulaMetadata(json.RawMessage(
		`{"adalqarau_e2e_principal":true}`,
	)))
	require.False(t, IsMarkedE2EAuthulaMetadata(json.RawMessage(
		`{"adalqarau_e2e_principal":"true"}`,
	)))
	require.False(t, IsMarkedE2EAuthulaMetadata(json.RawMessage(`not-json`)))
}
