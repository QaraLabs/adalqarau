package middleware_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/vanguard"
	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pbtelegram "github.com/QaraLabs/adalqarau/src/backend/internal/pb/telegram/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/telegram/v1/telegramv1connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"
)

var cyrillic = regexp.MustCompile(`\p{Cyrillic}`)

func failWith(t *testing.T, giveErr error) *connect.Error {
	t.Helper()
	handler := middleware.AppErrorConnectInterceptor(slog.New(slog.DiscardHandler))(
		func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
			return nil, giveErr
		},
	)
	_, err := handler(t.Context(), connect.NewRequest(&emptypb.Empty{}))
	var connectErr *connect.Error
	require.ErrorAs(t, err, &connectErr)
	return connectErr
}

func reasons(t *testing.T, err *connect.Error) []string {
	t.Helper()
	found := []string{}
	for _, detail := range err.Details() {
		value, valueErr := detail.Value()
		require.NoError(t, valueErr)
		if typed, ok := value.(*pbshared.ErrorDetail); ok {
			found = append(found, typed.GetReason())
		}
	}
	return found
}

func TestAppErrorConnectInterceptorMapsCategories(t *testing.T) {
	t.Parallel()

	cause := errors.New("pq: password authentication failed for user secret")
	tests := []struct {
		name   string
		err    error
		code   connect.Code
		reason string
	}{
		{"unauthenticated", apperror.Unauthorized(cause, apperror.ReasonUserNotFound), connect.CodeUnauthenticated, "user_not_found"},
		{"permission denied", apperror.AccessDenied(cause, apperror.ReasonAdminRequired), connect.CodePermissionDenied, "admin_required"},
		{"not found", apperror.NotFound(cause, apperror.ReasonReportNotFound), connect.CodeNotFound, "report_not_found"},
		{"invalid argument", apperror.BadRequest(cause, apperror.ReasonInvalidPagination), connect.CodeInvalidArgument, "invalid_pagination"},
		{"already exists", apperror.AlreadyExists(cause, apperror.ReasonInvalidRequest), connect.CodeAlreadyExists, "invalid_request"},
		{"internal", apperror.Internal(cause, apperror.ReasonReportListFailed), connect.CodeInternal, "report_list_failed"},
		{"unknown category", apperror.New(apperror.Category("future"), apperror.ReasonInvalidRequest, cause), connect.CodeInternal, "invalid_request"},
		{"no cause", apperror.BadRequest(nil, apperror.ReasonRegionRequired), connect.CodeInvalidArgument, "region_required"},
	}
	for _, tt := range tests {
		for name, err := range map[string]error{
			"direct":  tt.err,
			"wrapped": fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", tt.err)),
		} {
			t.Run(tt.name+"/"+name, func(t *testing.T) {
				t.Parallel()

				got := failWith(t, err)
				assert.Equal(t, tt.code, got.Code())
				assert.Equal(t, []string{tt.reason}, reasons(t, got))
				assert.Equal(t, strings.ReplaceAll(tt.reason, "_", " "), got.Message())
				assert.NotContains(t, got.Error(), "secret")
			})
		}
	}
}

func TestAppErrorConnectInterceptorSanitizesOtherErrors(t *testing.T) {
	t.Parallel()

	got := failWith(t, fmt.Errorf("query failed: %w", errors.New("dial tcp 10.0.0.5:5432: secret")))

	assert.Equal(t, connect.CodeInternal, got.Code())
	assert.Equal(t, "unexpected error", got.Message())
	assert.Equal(t, []string{"unexpected_error"}, reasons(t, got))
	assert.NotContains(t, got.Error(), "secret")
	assert.NotContains(t, got.Error(), "10.0.0.5")
}

func TestAppErrorConnectInterceptorMapsCancellation(t *testing.T) {
	t.Parallel()

	got := failWith(t, fmt.Errorf("list: %w", context.Canceled))

	assert.Equal(t, connect.CodeCanceled, got.Code())
	assert.Equal(t, "request canceled", got.Message())
	assert.Equal(t, []string{"request_canceled"}, reasons(t, got))
}

func TestAppErrorConnectInterceptorPassesConnectErrorsThrough(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		code connect.Code
	}{
		{name: "invalid argument", code: connect.CodeInvalidArgument},
		{name: "not found", code: connect.CodeNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			wantErr := connect.NewError(tt.code, errors.New("preserved message"))

			got := failWith(t, fmt.Errorf("outer: %w", wantErr))

			assert.Same(t, wantErr, got)
			assert.Equal(t, tt.code, got.Code())
			assert.Equal(t, "preserved message", got.Message())
			assert.Empty(t, reasons(t, got))
		})
	}
}

// An application error around a Connect error decides the response, which keeps a
// downstream failure wrapped by a handler from reaching the client verbatim.
func TestAppErrorConnectInterceptorPrefersApplicationError(t *testing.T) {
	t.Parallel()

	downstream := connect.NewError(connect.CodeUnavailable, errors.New("analytics secret"))

	got := failWith(t, apperror.Wrap(downstream, apperror.ReasonContractsFailed, apperror.Internal))

	assert.Equal(t, connect.CodeInternal, got.Code())
	assert.Equal(t, []string{"contracts_failed"}, reasons(t, got))
	assert.NotContains(t, got.Error(), "secret")
}

func TestAuthConnectInterceptorRejectsWithReason(t *testing.T) {
	t.Parallel()

	validate := func(context.Context, string) (auth.User, error) {
		return auth.User{}, apperror.Unauthorized(errors.New("token has invalid claims: secret"), apperror.ReasonInvalidOrExpiredToken)
	}
	tests := []struct {
		name          string
		authorization string
		reason        string
	}{
		{name: "missing", reason: "authorization_token_missing"},
		{name: "malformed", authorization: "Basic abc", reason: "invalid_authorization_token"},
		{name: "rejected", authorization: "Bearer abc", reason: "invalid_or_expired_token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handler := middleware.AuthConnectInterceptor(slog.New(slog.DiscardHandler), validate)(
				func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
					t.Fatal("handler must not run")
					return nil, nil
				},
			)
			request := connect.NewRequest(&emptypb.Empty{})
			if tt.authorization != "" {
				request.Header().Set("Authorization", tt.authorization)
			}

			_, err := handler(t.Context(), request)

			var got *connect.Error
			require.ErrorAs(t, err, &got)
			assert.Equal(t, connect.CodeUnauthenticated, got.Code())
			assert.Equal(t, []string{tt.reason}, reasons(t, got))
			assert.Falsef(t, cyrillic.MatchString(got.Message()), "message %q", got.Message())
			assert.NotContains(t, got.Error(), "secret")
		})
	}
}

func TestAuthConnectInterceptorDoesNotCallAnOutageAnInvalidToken(t *testing.T) {
	t.Parallel()

	// The web client drops the session of a rejected token, so a failure to
	// check the token must not reject it.
	for _, tt := range []struct {
		name   string
		err    error
		code   connect.Code
		reason string
	}{
		{name: "database outage", err: errors.New("sync app user: connection refused"), code: connect.CodeInternal, reason: "unexpected_error"},
		{name: "client went away", err: fmt.Errorf("sync app user: %w", context.Canceled), code: connect.CodeCanceled, reason: "request_canceled"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			validate := func(context.Context, string) (auth.User, error) { return auth.User{}, tt.err }
			handler := middleware.AuthConnectInterceptor(slog.New(slog.DiscardHandler), validate)(
				func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
					t.Fatal("handler must not run")
					return nil, nil
				},
			)
			request := connect.NewRequest(&emptypb.Empty{})
			request.Header().Set("Authorization", "Bearer abc")

			_, err := handler(t.Context(), request)

			var got *connect.Error
			require.ErrorAs(t, err, &got)
			assert.Equal(t, tt.code, got.Code())
			assert.Equal(t, []string{tt.reason}, reasons(t, got))
			assert.NotContains(t, got.Error(), "sync app user")
		})
	}
}

type telegramRecorder struct {
	mu       sync.Mutex
	messages []string
}

func (r *telegramRecorder) SendNotificationToAdminChat(_ context.Context, message string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages = append(r.messages, message)
	return nil
}

func (r *telegramRecorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.messages)
}

func TestAppErrorConnectInterceptorNamesTheMissingBuild(t *testing.T) {
	t.Parallel()
	notBuilt := fmt.Errorf("read: %w", apperror.ErrAnalyticsNotBuilt)

	for _, err := range []error{
		notBuilt,
		apperror.Internal(notBuilt, apperror.ReasonContractsFailed),
		apperror.NotFound(notBuilt, apperror.ReasonCompanyInformationFailed),
	} {
		mapped := failWith(t, err)
		assert.Equal(t, connect.CodeFailedPrecondition, mapped.Code())
		assert.Equal(t, []string{string(apperror.ReasonAnalyticsNotBuilt)}, reasons(t, mapped))
	}
}

func TestAppErrorConnectInterceptorNamesAnOutdatedBuild(t *testing.T) {
	t.Parallel()

	mapped := failWith(t, apperror.Internal(
		fmt.Errorf("read: %w", apperror.ErrAnalyticsOutdated), apperror.ReasonContractsFailed))
	assert.Equal(t, connect.CodeFailedPrecondition, mapped.Code())
	assert.Equal(t, []string{string(apperror.ReasonAnalyticsOutdated)}, reasons(t, mapped))
}

func TestErrorNotificationConnectInterceptorNotifiesServerFailures(t *testing.T) {
	t.Parallel()

	cause := errors.New("database unavailable")
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"internal application error", apperror.Internal(cause, apperror.ReasonContractsFailed), true},
		{"wrapped internal application error", fmt.Errorf("outer: %w", apperror.Internal(cause, apperror.ReasonContractsFailed)), true},
		{"internal connect error", connect.NewError(connect.CodeInternal, cause), true},
		{"client application error", apperror.BadRequest(cause, apperror.ReasonInvalidRequest), false},
		{"canceled application error", apperror.Internal(context.Canceled, apperror.ReasonContractsFailed), false},
		{"plain error", cause, false},
		{"a build of another release", apperror.Internal(apperror.ErrAnalyticsOutdated, apperror.ReasonContractsFailed), false},
		{"no analytics build yet", apperror.Internal(apperror.ErrAnalyticsNotBuilt, apperror.ReasonContractsFailed), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			recorder := &telegramRecorder{}
			handler := middleware.ErrorNotificationConnectInterceptor(t.Context(), slog.New(slog.DiscardHandler), recorder, config.ConfigTelegramErrorNotifications{
				Enabled:             true,
				RateLimitWindow:     "1m",
				DeduplicationWindow: "1m",
				MaxErrorsPerWindow:  10,
				MaxErrorBodySize:    4096,
			})(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
				return nil, tt.err
			})

			_, err := handler(t.Context(), connect.NewRequest(&emptypb.Empty{}))
			require.ErrorIs(t, err, tt.err)

			if tt.want {
				require.Eventually(t, func() bool { return recorder.count() == 1 }, time.Second, time.Millisecond)
				return
			}
			assert.Never(t, func() bool { return recorder.count() != 0 }, 20*time.Millisecond, time.Millisecond)
		})
	}
}

type failingTelegramService struct {
	telegramv1connect.UnimplementedTelegramServiceHandler
	err error
}

func (s failingTelegramService) Connect(
	context.Context,
	*connect.Request[pbtelegram.ConnectRequest],
) (*connect.Response[pbtelegram.ConnectResponse], error) {
	return nil, s.err
}

func newTranscodedTelegramServer(t *testing.T, err error) *httptest.Server {
	t.Helper()
	path, handler := telegramv1connect.NewTelegramServiceHandler(
		failingTelegramService{err: err},
		connect.WithInterceptors(middleware.AppErrorConnectInterceptor(slog.New(slog.DiscardHandler))),
	)
	transcoder, transcoderErr := vanguard.NewTranscoder([]*vanguard.Service{vanguard.NewService(path, handler)})
	require.NoError(t, transcoderErr)
	server := httptest.NewServer(transcoder)
	t.Cleanup(server.Close)
	return server
}

func TestAppErrorReachesRESTClientsThroughVanguard(t *testing.T) {
	t.Parallel()

	server := newTranscodedTelegramServer(t, apperror.NotFound(errors.New("secret"), apperror.ReasonUserNotFound))

	response, err := http.Post(server.URL+"/v1/telegram/auth/connect", "application/json", strings.NewReader(`{"code":"123456"}`))
	require.NoError(t, err)
	defer func() { require.NoError(t, response.Body.Close()) }()

	var body struct {
		Code    int32  `json:"code"`
		Message string `json:"message"`
		Details []struct {
			Type   string `json:"@type"`
			Reason string `json:"reason"`
		} `json:"details"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&body))
	assert.Equal(t, http.StatusNotFound, response.StatusCode)
	assert.Equal(t, int32(connect.CodeNotFound), body.Code)
	assert.Equal(t, "user not found", body.Message)
	require.Len(t, body.Details, 1)
	assert.Equal(t, "type.googleapis.com/shared.v1.ErrorDetail", body.Details[0].Type)
	assert.Equal(t, "user_not_found", body.Details[0].Reason)
}

func TestAppErrorReachesConnectClientsThroughVanguard(t *testing.T) {
	t.Parallel()

	server := newTranscodedTelegramServer(t, apperror.BadRequest(nil, apperror.ReasonInvalidConnectionCode))
	client := telegramv1connect.NewTelegramServiceClient(server.Client(), server.URL, connect.WithProtoJSON())

	_, err := client.Connect(t.Context(), connect.NewRequest(&pbtelegram.ConnectRequest{Code: "1"}))

	var got *connect.Error
	require.ErrorAs(t, err, &got)
	assert.Equal(t, connect.CodeInvalidArgument, got.Code())
	assert.Equal(t, []string{"invalid_connection_code"}, reasons(t, got))
}
