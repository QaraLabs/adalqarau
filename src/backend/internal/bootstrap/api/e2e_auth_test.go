package api

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	authulamodels "github.com/Authula/authula/models"
	"github.com/QaraLabs/adalqarau/src/backend/config"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/stretchr/testify/require"
)

func TestE2ESignInHandlerRejectsRequestsBeforeCredentialWork(t *testing.T) {
	t.Parallel()

	handler := &e2eSignInHandler{settings: config.E2EPasswordAuthSettings{
		Origin: "https://e2e.adalqarau.test",
	}}
	tests := map[string]struct {
		method      string
		origin      string
		contentType string
		wantStatus  int
	}{
		"method": {
			method: http.MethodGet, wantStatus: http.StatusMethodNotAllowed,
		},
		"missing origin": {
			method: http.MethodPost, contentType: "application/json", wantStatus: http.StatusForbidden,
		},
		"wrong origin": {
			method: http.MethodPost, origin: "https://attacker.test", contentType: "application/json", wantStatus: http.StatusForbidden,
		},
		"content type": {
			method: http.MethodPost, origin: "https://e2e.adalqarau.test", contentType: "text/plain", wantStatus: http.StatusUnsupportedMediaType,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			request := httptest.NewRequest(test.method, e2eSignInPath, strings.NewReader("{}"))
			if test.method == http.MethodPost {
				request.TLS = &tls.ConnectionState{}
			}
			request.Header.Set("Origin", test.origin)
			request.Header.Set("Content-Type", test.contentType)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			require.Equal(t, test.wantStatus, response.Code)
			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
			require.Equal(t, "nosniff", response.Header().Get("X-Content-Type-Options"))
		})
	}
}

func TestE2ERequestTransport(t *testing.T) {
	t.Parallel()

	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	tests := map[string]struct {
		remoteAddr       string
		forwardedProto   string
		tls              bool
		insecureLoopback bool
		origin           string
		wantSecure       bool
		wantAllowed      bool
	}{
		"direct TLS": {
			remoteAddr: "198.51.100.10:443", tls: true, wantSecure: true, wantAllowed: true,
		},
		"trusted TLS terminator": {
			remoteAddr: "10.1.2.3:1234", forwardedProto: "https", wantSecure: true, wantAllowed: true,
		},
		"rightmost forwarded proto": {
			remoteAddr: "10.1.2.3:1234", forwardedProto: "http, https", wantSecure: true, wantAllowed: true,
		},
		"untrusted spoof": {
			remoteAddr: "198.51.100.10:1234", forwardedProto: "https",
		},
		"trusted cleartext forwarding": {
			remoteAddr: "10.1.2.3:1234", forwardedProto: "http",
		},
		"explicit loopback HTTP": {
			remoteAddr: "127.0.0.1:1234", insecureLoopback: true, origin: "", wantAllowed: true,
		},
		"loopback tunnel": {
			remoteAddr: "172.18.0.1:1234", insecureLoopback: true, wantAllowed: true,
		},
		"public H2C": {
			remoteAddr: "198.51.100.10:1234", insecureLoopback: true, origin: "https://attacker.test",
		},
		"malformed peer": {
			remoteAddr:       "not-an-address",
			insecureLoopback: false,
			origin:           "https://attacker.test",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			request := httptest.NewRequest(http.MethodPost, e2eSignInPath, nil)
			request.Host = "127.0.0.1:7000"
			request.RemoteAddr = test.remoteAddr
			request.Header.Set("X-Forwarded-Proto", test.forwardedProto)
			if test.origin == "" {
				test.origin = "http://127.0.0.1:3001"
			}
			if name == "public H2C" {
				request.Host = "api.adalqarau.kz"
			}
			request.Header.Set("Origin", test.origin)
			if test.tls {
				request.TLS = &tls.ConnectionState{}
			}
			secure, allowed := e2eRequestTransport(request, config.E2EPasswordAuthSettings{
				TrustedProxies:       trusted,
				InsecureLoopbackHTTP: test.insecureLoopback,
				Origin:               "http://127.0.0.1:7000",
			})
			require.Equal(t, test.wantSecure, secure)
			require.Equal(t, test.wantAllowed, allowed)
		})
	}
}

func TestE2ESignInOriginAllowed(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		origin   string
		settings string
		want     bool
	}{
		"exact origin": {
			origin:   "https://e2e.adalqarau.test",
			settings: "https://e2e.adalqarau.test",
			want:     true,
		},
		"different origin": {
			origin:   "https://attacker.test",
			settings: "http://127.0.0.1:7000",
			want:     false,
		},
		"same loopback hostname any port": {
			origin:   "http://127.0.0.1:3001",
			settings: "http://127.0.0.1:7000",
			want:     true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := e2eSignInOriginAllowed(test.origin, test.settings)
			require.Equal(t, test.want, got)
		})
	}

	require.False(t, e2eSignInOriginAllowed("", "http://127.0.0.1:7000"))
}

func TestDecodeE2ESignInRequestRequiresCanonicalRunID(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequest(
		http.MethodPost,
		e2eSignInPath,
		strings.NewReader(`{"username":"e2e.test","password":"secret","runId":"5D1C2C86-8529-44F7-8213-209059756F84"}`),
	)
	response := httptest.NewRecorder()

	_, _, ok := decodeE2ESignInRequest(response, request)

	require.False(t, ok)
	require.Equal(t, http.StatusBadRequest, response.Code)
}

func TestTrustedClientAddress(t *testing.T) {
	t.Parallel()

	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	request := httptest.NewRequest(http.MethodPost, e2eSignInPath, nil)
	request.RemoteAddr = "10.0.0.2:1234"
	request.Header.Set("X-Forwarded-For", "198.51.100.20, 10.0.0.3")

	require.Equal(t, "198.51.100.20", trustedClientAddress(request, trusted).String())

	request.RemoteAddr = "192.0.2.10:1234"
	require.Equal(t, "192.0.2.10", trustedClientAddress(request, trusted).String())
}

func TestRetryAfterHeaderRoundsUpToOneSecond(t *testing.T) {
	t.Parallel()

	require.Equal(t, "1", retryAfterHeader(time.Millisecond))
	require.Equal(t, "2", retryAfterHeader(1001*time.Millisecond))
	require.Equal(t, "2", retryAfterHeader(1500*time.Millisecond))
	require.Equal(t, "2", retryAfterHeader(1999*time.Millisecond))
	require.Equal(t, "2", retryAfterHeader(2*time.Second))
}

func TestE2EEmailPasswordSignInGuardRejectsPublicCalls(t *testing.T) {
	t.Parallel()

	guard := e2eEmailPasswordSignInGuard(nil, 42)
	markedUser := &authulamodels.User{
		ID:       "authula-e2e-user",
		Metadata: map[string]any{authsvc.E2EAuthulaMetadataKey: true},
	}

	require.ErrorIs(t, guard(context.Background(), markedUser), authsvc.ErrInvalidE2ECredentials)
	require.ErrorIs(
		t,
		guard(context.WithValue(context.Background(), e2eEmailPasswordContextKey{}, true), &authulamodels.User{}),
		authsvc.ErrInvalidE2ECredentials,
	)
}

func TestBlockPublicEmailPasswordRoutes(t *testing.T) {
	t.Parallel()

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := blockPublicEmailPasswordRoutes(next)

	blocked := httptest.NewRecorder()
	handler.ServeHTTP(
		blocked,
		httptest.NewRequest(http.MethodPost, "/api/auth/email-password/sign-in", nil),
	)
	require.Equal(t, http.StatusNotFound, blocked.Code)

	google := httptest.NewRecorder()
	handler.ServeHTTP(
		google,
		httptest.NewRequest(http.MethodGet, "/api/auth/oauth2/sign-in/google", nil),
	)
	require.Equal(t, http.StatusNoContent, google.Code)
}
