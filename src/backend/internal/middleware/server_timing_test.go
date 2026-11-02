package middleware_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync/atomic"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
)

func TestServerTimingConnectInterceptorAddsNumericTiming(t *testing.T) {
	interceptor := middleware.ServerTimingConnectInterceptor(
		func(string) (string, bool) { return "interactive", true },
	)
	handler := interceptor(func(
		context.Context,
		connect.AnyRequest,
	) (connect.AnyResponse, error) {
		return connect.NewResponse(&emptypb.Empty{}), nil
	})

	resp, err := handler(t.Context(), connect.NewRequest(&emptypb.Empty{}))
	require.NoError(t, err)
	require.Regexp(
		t,
		regexp.MustCompile(`^app;dur=[0-9]+\.[0-9]{3};desc="interactive"$`),
		resp.Header().Get(middleware.ServerTimingHeader),
	)
	require.Equal(t, "interactive", resp.Header().Get(middleware.SLOClassHeader))
}

func TestServerTimingConnectInterceptorAddsTimingToConnectError(t *testing.T) {
	interceptor := middleware.ServerTimingConnectInterceptor(
		func(string) (string, bool) { return "job_start", true },
	)
	handler := interceptor(func(
		context.Context,
		connect.AnyRequest,
	) (connect.AnyResponse, error) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid"))
	})

	_, err := handler(t.Context(), connect.NewRequest(&emptypb.Empty{}))
	require.Error(t, err)
	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	require.Contains(t, connectErr.Meta().Get(middleware.ServerTimingHeader), "app;dur=")
	require.Equal(t, "job_start", connectErr.Meta().Get(middleware.SLOClassHeader))
}

func TestServerTimingConnectInterceptorFailsClosedBeforeUnknownProcedure(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	interceptor := middleware.ServerTimingConnectInterceptor(
		func(string) (string, bool) { return "", false },
	)
	handler := interceptor(func(
		context.Context,
		connect.AnyRequest,
	) (connect.AnyResponse, error) {
		calls.Add(1)
		return connect.NewResponse(&emptypb.Empty{}), nil
	})

	_, err := handler(t.Context(), connect.NewRequest(&emptypb.Empty{}))
	require.Error(t, err)
	require.Zero(t, calls.Load())
	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	require.Equal(t, connect.CodeInternal, connectErr.Code())
	require.Contains(t, connectErr.Meta().Get(middleware.ServerTimingHeader), "app;dur=")
	require.Equal(t, "unclassified", connectErr.Meta().Get(middleware.SLOClassHeader))
}

func TestServerTimingConnectInterceptorAddsTimingAfterAppErrorComposition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		giveErr error
		want    connect.Code
	}{
		{name: "raw", giveErr: errors.New("database unavailable"), want: connect.CodeInternal},
		{name: "cancelled", giveErr: context.Canceled, want: connect.CodeCanceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := middleware.ServerTimingConnectInterceptor(
				func(string) (string, bool) { return "interactive", true },
			)(middleware.AppErrorConnectInterceptor(slog.New(slog.DiscardHandler))(func(
				context.Context,
				connect.AnyRequest,
			) (connect.AnyResponse, error) {
				return nil, tt.giveErr
			}))

			_, err := handler(t.Context(), connect.NewRequest(&emptypb.Empty{}))
			require.Error(t, err)
			var connectErr *connect.Error
			require.ErrorAs(t, err, &connectErr)
			require.Equal(t, tt.want, connectErr.Code())
			require.Contains(t, connectErr.Meta().Get(middleware.ServerTimingHeader), "app;dur=")
			require.Equal(t, "interactive", connectErr.Meta().Get(middleware.SLOClassHeader))
		})
	}
}

func TestServerTimingHTTPMiddlewareAddsFreshOuterTimingForCacheHit(t *testing.T) {
	t.Parallel()

	handler := middleware.ServerTimingHTTPMiddleware(
		func(string) (string, bool) { return "interactive", true },
	)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set(middleware.CacheStatusHeader, "hit")
		w.Header().Set(middleware.ServerTimingHeader, `app;dur=999.000;desc="stale"`)
		w.Header().Del(middleware.ServerTimingHeader)
		w.WriteHeader(http.StatusNoContent)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))

	require.Equal(t, "interactive", response.Header().Get(middleware.SLOClassHeader))
	require.Regexp(
		t,
		regexp.MustCompile(`^http;dur=[0-9]+\.[0-9]{3};desc="interactive,cache_hit"$`),
		response.Header().Get(middleware.ServerTimingHeader),
	)
}

func TestServerTimingHTTPMiddlewarePreservesFlusherAndTimesBeforeFlush(t *testing.T) {
	t.Parallel()

	handler := middleware.ServerTimingHTTPMiddleware(nil)(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			flusher, ok := w.(http.Flusher)
			require.True(t, ok)
			flusher.Flush()
		},
	))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/stream", nil))

	require.True(t, response.Flushed)
	require.Regexp(
		t,
		regexp.MustCompile(`^http;dur=[0-9]+\.[0-9]{3}$`),
		response.Header().Get(middleware.ServerTimingHeader),
	)
}
