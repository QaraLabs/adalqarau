package middleware

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequestAccessTokenPrefersBearerHeader(t *testing.T) {
	t.Parallel()

	header := http.Header{}
	header.Set("Authorization", "Bearer header-token")

	token, err := requestAccessToken(header)
	require.NoError(t, err)
	require.Equal(t, "header-token", token)
}

func TestRequestAccessTokenIgnoresCookies(t *testing.T) {
	t.Parallel()

	header := http.Header{}
	header.Set("Cookie", "session=cookie-token")

	token, err := requestAccessToken(header)
	require.NoError(t, err)
	require.Empty(t, token)
}

func TestRequestAccessTokenRejectsMalformedBearerHeader(t *testing.T) {
	t.Parallel()

	header := http.Header{}
	header.Set("Authorization", "header-token")

	_, err := requestAccessToken(header)
	require.Error(t, err)
}
