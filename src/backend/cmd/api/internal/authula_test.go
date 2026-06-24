package internal

import (
	"encoding/json"
	"testing"

	appauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/stretchr/testify/require"
)

func TestAppSessionUserFromAuthUser_MatchesFrontendSessionShape(t *testing.T) {
	user := appauth.User{
		Username:          "user@example.com",
		Name:              "Google User",
		Roles:             appauth.UserRoles{appauth.UserRoleViewer},
		Regions:           region.Regions{region.Astana, region.Almaty},
		TelegramConnected: true,
		Provider:          appauth.ProviderGoogle,
		GoogleEmail:       "user@example.com",
	}

	payload, err := json.Marshal(appSessionPayload{
		AccessToken:  "access",
		RefreshToken: "refresh",
		User:         appSessionUserFromAuthUser(user),
	})
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(payload, &got))
	require.Equal(t, "access", got["accessToken"])
	require.Equal(t, "refresh", got["refreshToken"])

	gotUser, ok := got["user"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "user@example.com", gotUser["username"])
	require.Equal(t, "Google User", gotUser["name"])
	require.Equal(t, []any{float64(appauth.UserRoleViewer)}, gotUser["roles"])
	require.Equal(t, []any{float64(region.Astana), float64(region.Almaty)}, gotUser["regions"])
	require.Equal(t, true, gotUser["telegramConnected"])
	require.Equal(t, appauth.ProviderGoogle, gotUser["provider"])
	require.Equal(t, "user@example.com", gotUser["googleEmail"])
	require.NotContains(t, gotUser, "Username")
	require.NotContains(t, gotUser, "GoogleEmail")
}
