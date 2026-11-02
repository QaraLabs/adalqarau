package middleware_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestViewerAccessConnectInterceptorAllowsExportsAndRejectsOperationalWrites(t *testing.T) {
	t.Parallel()

	tests := []struct {
		procedure  string
		wantStatus int
	}{
		{procedure: "/unload_excel.v1.UnloadExcelService/CreateUnload"},
		{procedure: "/auth.v1.AuthService/UpdateUserRegions"},
		{
			procedure:  "/indicators.v1.DuplicatePlanCostsService/ProcessDuplicatePlanCosts",
			wantStatus: http.StatusForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.procedure, func(t *testing.T) {
			called := false
			handler := connect.NewUnaryHandler(
				tt.procedure,
				func(context.Context, *connect.Request[emptypb.Empty]) (*connect.Response[emptypb.Empty], error) {
					called = true
					return connect.NewResponse(&emptypb.Empty{}), nil
				},
				connect.WithInterceptors(
					contextRoleInterceptor(auth.UserRoles{auth.UserRoleViewer}),
					middleware.AppErrorConnectInterceptor(slog.New(slog.DiscardHandler)),
					middleware.ViewerAccessConnectInterceptor(slog.New(slog.DiscardHandler)),
				),
			)
			request := httptest.NewRequest(http.MethodPost, tt.procedure, nil)
			request.Header.Set("Content-Type", "application/proto")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if tt.wantStatus == 0 {
				assert.True(t, called)
				return
			}
			assert.Equal(t, tt.wantStatus, recorder.Code)
			assert.False(t, called)
		})
	}
}
