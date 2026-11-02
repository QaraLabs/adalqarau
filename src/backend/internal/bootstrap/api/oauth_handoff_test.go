package api

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authulamodels "github.com/Authula/authula/models"
	"github.com/stretchr/testify/require"
)

func TestOAuthHandoffValidatedRedirectURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		giveFrontendURL string
		giveRedirectTo  string
		wantRedirectTo  string
		wantErr         bool
	}{
		{
			name:            "uses the default callback",
			giveFrontendURL: "https://adalqarau.kz",
			wantRedirectTo:  "https://adalqarau.kz/auth/callback",
		},
		{
			name:            "allows a same-origin callback with query parameters",
			giveFrontendURL: "https://adalqarau.kz",
			giveRedirectTo:  "https://adalqarau.kz/auth/callback?language=kk&next=%2Fdashboard",
			wantRedirectTo:  "https://adalqarau.kz/auth/callback?language=kk&next=%2Fdashboard",
		},
		{
			name:            "allows HTTP on the configured localhost origin",
			giveFrontendURL: "http://localhost:3000",
			giveRedirectTo:  "http://localhost:3000/auth/callback?language=kk",
			wantRedirectTo:  "http://localhost:3000/auth/callback?language=kk",
		},
		{
			name:            "rejects a different origin",
			giveFrontendURL: "https://adalqarau.kz",
			giveRedirectTo:  "https://example.com/auth/callback",
			wantErr:         true,
		},
		{
			name:            "rejects a scheme downgrade",
			giveFrontendURL: "https://adalqarau.kz",
			giveRedirectTo:  "http://adalqarau.kz/auth/callback",
			wantErr:         true,
		},
		{
			name:            "rejects userinfo",
			giveFrontendURL: "https://adalqarau.kz",
			giveRedirectTo:  "https://user@adalqarau.kz/auth/callback",
			wantErr:         true,
		},
		{
			name:            "rejects a hostname with the trusted hostname as prefix",
			giveFrontendURL: "https://adalqarau.kz",
			giveRedirectTo:  "https://adalqarau.kz.example.com/auth/callback",
			wantErr:         true,
		},
		{
			name:            "rejects a subdomain",
			giveFrontendURL: "https://adalqarau.kz",
			giveRedirectTo:  "https://login.adalqarau.kz/auth/callback",
			wantErr:         true,
		},
		{
			name:            "rejects a different port",
			giveFrontendURL: "https://adalqarau.kz",
			giveRedirectTo:  "https://adalqarau.kz:444/auth/callback",
			wantErr:         true,
		},
		{
			name:            "rejects a protocol-relative URL",
			giveFrontendURL: "https://adalqarau.kz",
			giveRedirectTo:  "//adalqarau.kz/auth/callback",
			wantErr:         true,
		},
		{
			name:            "rejects a relative callback",
			giveFrontendURL: "https://adalqarau.kz",
			giveRedirectTo:  "/auth/callback",
			wantErr:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handoff := &oauthHandoff{logger: slog.New(slog.DiscardHandler), frontendURL: tt.giveFrontendURL}
			redirectTo, err := handoff.validatedRedirectURL(tt.giveRedirectTo)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantRedirectTo, redirectTo)
		})
	}
}

func TestCleanupOAuthSessionLogsFailureWithoutExposingSession(t *testing.T) {
	t.Parallel()
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	cleanupErr := errors.New("session store unavailable")
	called := false

	cleanupOAuthSession(context.Background(), logger, "sensitive-session-id", "user_lookup_failed", func(_ context.Context, sessionID string) error {
		called = true
		require.Equal(t, "sensitive-session-id", sessionID)
		return cleanupErr
	})

	require.True(t, called)
	logEntry := output.String()
	require.Contains(t, logEntry, "OAuth session cleanup failed")
	require.Contains(t, logEntry, "session store unavailable")
	require.Contains(t, logEntry, "user_lookup_failed")
	require.Contains(t, logEntry, "api.oauthHandoff.cleanupSession")
	require.False(t, strings.Contains(logEntry, "sensitive-session-id"))
}

func TestCleanupOAuthSessionSuccessDoesNotLog(t *testing.T) {
	t.Parallel()
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))

	cleanupOAuthSession(context.Background(), logger, "session-id", "user_provisioning_failed", func(context.Context, string) error {
		return nil
	})

	require.Empty(t, output.String())
}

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

	handoff := &oauthHandoff{logger: slog.New(slog.DiscardHandler)}
	request := httptest.NewRequest(http.MethodGet, googleOAuthCallbackPath, nil)
	reqCtx := &authulamodels.RequestContext{Request: request}

	require.True(t, handoff.isGoogleCallback(reqCtx))

	request = httptest.NewRequest(http.MethodPost, googleOAuthCallbackPath, nil)
	reqCtx.Request = request
	require.False(t, handoff.isGoogleCallback(reqCtx))
}

func TestSkipCallbackTokenMint(t *testing.T) {
	t.Parallel()

	handoff := &oauthHandoff{logger: slog.New(slog.DiscardHandler)}
	reqCtx := &authulamodels.RequestContext{Values: make(map[string]any)}

	require.NoError(t, handoff.skipCallbackTokenMint(reqCtx))
	require.Equal(
		t,
		true,
		reqCtx.Values[authulamodels.ContextAuthIdempotentSkipTokensMint.String()],
	)
}
