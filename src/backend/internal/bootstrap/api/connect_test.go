package api

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
)

func TestConnectHTTPHandlerProtectedRequestAlwaysReachesAuth(t *testing.T) {
	handler := connectHTTPHandler(config.Config{}, http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "unauthenticated", http.StatusUnauthorized)
		},
	))

	response := httptest.NewRecorder()
	handler.ServeHTTP(
		response,
		httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase", nil),
	)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	if got := response.Header().Get(middleware.CacheStatusHeader); got != "" {
		t.Fatalf("cache status = %q, want empty", got)
	}
}

func TestStartHTTPServerBindsSynchronously(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("occupy listener: %v", err)
	}
	defer occupied.Close()

	server := &http.Server{Addr: occupied.Addr().String()}
	_, _, err = startHTTPServer(server)
	if err == nil {
		t.Fatal("startHTTPServer() error = nil, want bind failure")
	}
}

func TestStartHTTPServerPropagatesServeError(t *testing.T) {
	server := &http.Server{Addr: "127.0.0.1:0"}
	listener, serveErrors, err := startHTTPServer(server)
	if err != nil {
		t.Fatalf("startHTTPServer() error = %v", err)
	}

	closeErr := listener.Close()
	if closeErr != nil {
		t.Fatalf("close listener: %v", closeErr)
	}
	serveErr := <-serveErrors
	if serveErr == nil {
		t.Fatal("serve error = nil, want listener failure")
	}
	if errors.Is(serveErr, http.ErrServerClosed) {
		t.Fatal("serve error = ErrServerClosed, want unexpected listener failure")
	}
	if !errors.Is(serveErr, net.ErrClosed) {
		t.Fatalf("serve error = %v, want net.ErrClosed", serveErr)
	}
}
