package api

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJWTSessionID(t *testing.T) {
	t.Parallel()

	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"session_id":"session-123"}`))
	sessionID, err := jwtSessionID("header." + payload + ".signature")

	require.NoError(t, err)
	require.Equal(t, "session-123", sessionID)
}

func TestJWTSessionIDRejectsMissingClaim(t *testing.T) {
	t.Parallel()

	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"user-123"}`))
	_, err := jwtSessionID("header." + payload + ".signature")

	require.Error(t, err)
}
