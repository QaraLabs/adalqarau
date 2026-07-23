package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	adminv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestAdminAuthorizationConnectInterceptorCoversEveryAdminProcedure(t *testing.T) {
	t.Parallel()

	procedures := []struct {
		name        string
		destructive bool
	}{
		{"GetRecentUserActions", false},
		{"DeleteCompanyReport", true},
		{"DeleteUnload", true},
		{"ClearAllExports", true},
		{"GetCompanyReports", false},
		{"GetUnloads", false},
		{"ListSyncRuns", false},
		{"ListSyncTasks", false},
		{"RetryDeadLetterSyncTasks", true},
		{"SetSyncPipelinePaused", true},
		{"ListIndicatorAccessFlags", false},
		{"UpdateIndicatorAccessFlag", true},
	}

	descriptor := adminv1.File_admin_v1_admin_proto.Services().ByName("AdminService")
	descriptorNames := make([]string, 0, descriptor.Methods().Len())
	for i := 0; i < descriptor.Methods().Len(); i++ {
		descriptorNames = append(descriptorNames, string(descriptor.Methods().Get(i).Name()))
	}
	tableNames := make([]string, 0, len(procedures))
	for _, procedure := range procedures {
		tableNames = append(tableNames, procedure.name)
	}
	sort.Strings(descriptorNames)
	sort.Strings(tableNames)
	require.Equal(t, descriptorNames, tableNames, "the authorization matrix must enumerate every AdminService RPC")

	roles := []struct {
		name     string
		roles    auth.UserRoles
		wantCode connect.Code
	}{
		{name: "ordinary", roles: auth.UserRoles{auth.UserRoleUser}, wantCode: connect.CodePermissionDenied},
		{name: "viewer", roles: auth.UserRoles{auth.UserRoleViewer}, wantCode: connect.CodePermissionDenied},
		{name: "admin", roles: auth.UserRoles{auth.UserRoleAdmin}, wantCode: connect.CodeUnknown},
	}

	for _, procedure := range procedures {
		procedure := procedure
		kind := "read"
		if procedure.destructive {
			kind = "destructive"
		}
		for _, role := range roles {
			role := role
			t.Run(kind+"/"+procedure.name+"/"+role.name, func(t *testing.T) {
				t.Parallel()
				var called bool
				path := "/admin.v1.AdminService/" + procedure.name
				handler := connect.NewUnaryHandler(
					path,
					func(context.Context, *connect.Request[emptypb.Empty]) (*connect.Response[emptypb.Empty], error) {
						called = true
						return connect.NewResponse(&emptypb.Empty{}), nil
					},
					connect.WithInterceptors(contextRoleInterceptor(role.roles), middleware.AdminAuthorizationConnectInterceptor()),
				)
				server := httptest.NewServer(handler)
				t.Cleanup(server.Close)
				client := connect.NewClient[emptypb.Empty, emptypb.Empty](server.Client(), server.URL+path)
				_, err := client.CallUnary(t.Context(), connect.NewRequest(&emptypb.Empty{}))
				if role.wantCode == connect.CodeUnknown {
					require.NoError(t, err)
					assert.True(t, called)
					return
				}
				require.Error(t, err)
				assert.Equal(t, role.wantCode, connect.CodeOf(err))
				assert.False(t, called)
			})
		}
	}
}

func TestAdminAuthorizationConnectInterceptorFailsClosedAndPreservesOtherServices(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		procedure string
		wantCode  connect.Code
	}{
		{name: "admin without authenticated context", procedure: "/admin.v1.AdminService/GetUnloads", wantCode: connect.CodeUnauthenticated},
		{name: "public procedure unchanged", procedure: "/visualization.v1.VisualizationService/GetMarketStats", wantCode: connect.CodeUnknown},
		{name: "auth procedure unchanged", procedure: "/auth.v1.AuthService/GetCurrentUser", wantCode: connect.CodeUnknown},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			called := false
			handler := connect.NewUnaryHandler(
				tt.procedure,
				func(context.Context, *connect.Request[emptypb.Empty]) (*connect.Response[emptypb.Empty], error) {
					called = true
					return connect.NewResponse(&emptypb.Empty{}), nil
				},
				connect.WithInterceptors(middleware.AdminAuthorizationConnectInterceptor()),
			)
			request := httptest.NewRequest(http.MethodPost, tt.procedure, nil)
			request.Header.Set("Content-Type", "application/proto")
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if tt.wantCode == connect.CodeUnknown {
				assert.True(t, called)
				return
			}
			assert.False(t, called)
			assert.Equal(t, http.StatusUnauthorized, recorder.Code)
		})
	}
}

func contextRoleInterceptor(roles auth.UserRoles) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			ctx = context_info.SetContextInfo(ctx, context_info.ContextInfo{
				UserID: 1, Username: "test-user", Regions: region.Regions{}, Roles: roles,
			})
			return next(ctx, req)
		}
	}
}
