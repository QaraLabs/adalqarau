package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	authulamodels "github.com/Authula/authula/models"
	"github.com/stretchr/testify/require"
)

func TestAppendQueryValue(t *testing.T) {
	t.Parallel()

	result, err := appendQueryValue(
		"https://adalqarau.kz/auth/callback?language=kk",
		"code",
		"one-time-code",
	)

	require.NoError(t, err)
	require.Equal(
		t,
		"https://adalqarau.kz/auth/callback?code=one-time-code&language=kk",
		result,
	)
}

func TestGoogleCallbackMatcher(t *testing.T) {
	t.Parallel()

	handoff := &oauthHandoff{}
	request := httptest.NewRequest(http.MethodGet, googleOAuthCallbackPath, nil)
	reqCtx := &authulamodels.RequestContext{Request: request}

	require.True(t, handoff.isGoogleCallback(reqCtx))

	request = httptest.NewRequest(http.MethodPost, googleOAuthCallbackPath, nil)
	reqCtx.Request = request
	require.False(t, handoff.isGoogleCallback(reqCtx))
}

func TestSkipCallbackTokenMint(t *testing.T) {
	t.Parallel()

	handoff := &oauthHandoff{}
	reqCtx := &authulamodels.RequestContext{Values: make(map[string]any)}

	require.NoError(t, handoff.skipCallbackTokenMint(reqCtx))
	require.Equal(
		t,
		true,
		reqCtx.Values[authulamodels.ContextAuthIdempotentSkipTokensMint.String()],
	)
}
