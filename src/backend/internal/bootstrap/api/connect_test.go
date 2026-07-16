package api

import (
	"context"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
)

type connectCacheQueriesStub struct {
	response []byte
}

func (queries *connectCacheQueriesStub) GetIndicatorResponseCache(
	context.Context,
	string,
) (db.IndicatorResponseCache, error) {
	return db.IndicatorResponseCache{Response: queries.response}, nil
}

func (*connectCacheQueriesStub) UpsertIndicatorResponseCache(
	context.Context,
	db.UpsertIndicatorResponseCacheParams,
) error {
	return nil
}

func TestConnectHTTPHandlerClassifiesRealCacheHitsWithoutReplayingCookies(t *testing.T) {
	queries := &connectCacheQueriesStub{response: []byte(
		`{"statusCode":200,"header":{` +
			`"Server-Timing":["app;dur=999.000"],` +
			`"Set-Cookie":["stale-session=1"],` +
			`"X-AdalQarau-SLO-Class":["stale"]},` +
			`"body":"` + base64.StdEncoding.EncodeToString([]byte("cached")) + `"}`,
	)}
	handler := connectHTTPHandler(config.Config{}, queries, http.HandlerFunc(
		func(http.ResponseWriter, *http.Request) {
			t.Fatal("cache hit reached the downstream handler")
		},
	))

	response := httptest.NewRecorder()
	handler.ServeHTTP(
		response,
		httptest.NewRequest(http.MethodGet, "/v1/contract_sum_increase", nil),
	)

	if response.Body.String() != "cached" {
		t.Fatalf("body = %q, want cached", response.Body.String())
	}
	if got := response.Header().Get(middleware.CacheStatusHeader); got != "hit" {
		t.Fatalf("cache status = %q, want hit", got)
	}
	if got := response.Header().Get(middleware.SLOClassHeader); got != "interactive" {
		t.Fatalf("SLO class = %q, want interactive", got)
	}
	if got := response.Header().Values("Set-Cookie"); len(got) != 0 {
		t.Fatalf("Set-Cookie = %v, want none", got)
	}
	timing := response.Header().Get(middleware.ServerTimingHeader)
	if !regexp.MustCompile(
		`^http;dur=[0-9]+\.[0-9]{3};desc="interactive,cache_hit"$`,
	).MatchString(timing) {
		t.Fatalf("Server-Timing = %q, want fresh cache-hit timing", timing)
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
