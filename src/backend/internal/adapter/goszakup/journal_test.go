package goszakup

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
)

func TestJournalErrorClass(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name      string
		response  *http.Response
		wantClass string
		wantRetry bool
	}{
		{name: "request timeout", response: &http.Response{StatusCode: http.StatusRequestTimeout}, wantClass: "timeout", wantRetry: true},
		{name: "rate limit", response: &http.Response{StatusCode: http.StatusTooManyRequests}, wantClass: "rate_limit", wantRetry: true},
		{name: "server", response: &http.Response{StatusCode: http.StatusBadGateway}, wantClass: "server", wantRetry: true},
		{name: "decode", response: &http.Response{StatusCode: http.StatusOK}, wantClass: "decode", wantRetry: true},
		{name: "unauthorized", response: &http.Response{StatusCode: http.StatusUnauthorized}, wantClass: "permanent_http"},
		{name: "network", wantClass: "network", wantRetry: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			class, retry := journalErrorClass(test.response, errors.New("failure"))
			if class != test.wantClass || retry != test.wantRetry {
				t.Fatalf("class/retry = %q/%v, want %q/%v", class, retry, test.wantClass, test.wantRetry)
			}
		})
	}
}

func TestJournalClientFollowsBoundedPagination(t *testing.T) {
	t.Parallel()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		if request.URL.Path != "/v3/journal" || request.URL.Query().Get("date_from") != "2026-09-02" || request.URL.Query().Get("date_to") != "2026-09-02" {
			t.Errorf("unexpected journal URL %s", request.URL.String())
		}
		if request.Header.Get("Authorization") != "Bearer token" {
			t.Errorf("unexpected authorization header")
		}
		response.Header().Set("Content-Type", "application/json")
		if request.URL.Query().Get("page") == "next" {
			_, _ = response.Write([]byte(`{"total":2,"items":[{"object_id":"2","action":"D","date_action":"2026-09-02 11:00:00","service_name":"contract"}]}`))
			return
		}
		_, _ = response.Write([]byte(`{"total":2,"next_page":"/v3/journal?page=next&search_after=1","items":[{"object_id":"1","action":"U","date_action":"2026-09-02 10:00:00","service_name":"contract"}]}`))
	}))
	defer server.Close()

	client, err := NewJournalClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	events, stats, err := client.Fetch(context.Background(), day, day, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || stats.Pages != 2 || stats.Events != 2 || requests.Load() != 2 {
		t.Fatalf("events/stats/requests = %d/%+v/%d", len(events), stats, requests.Load())
	}
}

func TestJournalClientClassifiesRetryAndPermanentFailure(t *testing.T) {
	t.Parallel()
	t.Run("rate limit", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			if requests.Add(1) == 1 {
				response.Header().Set("Retry-After", "0")
				response.WriteHeader(http.StatusTooManyRequests)
				return
			}
			_, _ = response.Write([]byte(`{"total":0,"items":[]}`))
		}))
		defer server.Close()
		client, _ := NewJournalClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
		day := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
		_, stats, err := client.Fetch(context.Background(), day, day, 1)
		if err != nil || stats.RateLimitRetries != 1 || requests.Load() != 2 {
			t.Fatalf("stats/error/requests = %+v/%v/%d", stats, err, requests.Load())
		}
	})

	t.Run("unauthorized", func(t *testing.T) {
		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			requests.Add(1)
			response.WriteHeader(http.StatusUnauthorized)
		}))
		defer server.Close()
		client, _ := NewJournalClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
		day := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
		_, _, err := client.Fetch(context.Background(), day, day, 1)
		if err == nil {
			t.Fatal("expected unauthorized error")
		}
		if !syncing.IsProcurementAuthenticationError(err) || syncing.IsProcurementRetryable(err) {
			t.Fatalf("error %v must be a rejected credential that is not retried", err)
		}
		if requests.Load() != 1 {
			t.Fatalf("requests = %d, want 1", requests.Load())
		}
	})
}

func TestJournalClientRejectsUnsafeNextPage(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		_, _ = response.Write([]byte(`{"total":2,"next_page":"https://example.com/v3/journal?page=next&search_after=1","items":[{}]}`))
	}))
	defer server.Close()
	client, _ := NewJournalClient(slog.New(slog.DiscardHandler), server.URL, "token", server.Client())
	day := time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC)
	if _, _, err := client.Fetch(context.Background(), day, day, 2); err == nil {
		t.Fatal("expected unsafe next_page error")
	}
}
