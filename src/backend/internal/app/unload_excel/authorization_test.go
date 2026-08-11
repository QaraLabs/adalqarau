package unloadexcel

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

type authorizationServiceStub struct {
	target string
	scope  export.AccessScope
}

func (*authorizationServiceStub) CanExportIndicator(context.Context, export.Indicator) (bool, error) {
	return true, nil
}

func (*authorizationServiceStub) CreateUnload(context.Context, export.Unload) (int64, error) {
	return 0, nil
}
func (*authorizationServiceStub) CancelUnload(context.Context, int64, export.AccessScope) error {
	return nil
}
func (*authorizationServiceStub) GetUnloadList(context.Context, export.AccessScope) ([]export.Unload, error) {
	return nil, nil
}
func (s *authorizationServiceStub) GetUnloadListByLogin(_ context.Context, target string, scope export.AccessScope) ([]export.Unload, error) {
	s.target, s.scope = target, scope
	return nil, nil
}
func (*authorizationServiceStub) GetDownloadURL(context.Context, int64, export.AccessScope) (string, error) {
	return "https://example.test/export.xlsx", nil
}

func TestGetUnloadListNeverTrustsCallerLoginForOrdinaryUser(t *testing.T) {
	stub := &authorizationServiceStub{}
	implementation := &Implementation{svc: stub}
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 17, Username: "owner", Roles: auth.UserRoles{auth.UserRoleUser}, Regions: region.Regions{region.Astana},
	})

	_, err := implementation.GetUnloadList(ctx, connect.NewRequest(&pb.GetUnloadListRequest{Login: "victim"}))
	require.NoError(t, err)
	require.Equal(t, "owner", stub.target)
	require.Equal(t, int32(17), stub.scope.UserID)
	require.False(t, stub.scope.AdminOverride)
}

func TestUnloadAccessScopeCarriesE2ERunIsolation(t *testing.T) {
	const runID = "7f8d10ee-5c7f-45b3-a304-65881d24ca9b"
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 17, Username: "e2e", Roles: auth.UserRoles{auth.UserRoleUser}, Regions: region.Regions{region.Astana}, IsE2E: true, E2ERunID: runID,
	})

	scope, err := unloadAccessScope(ctx, false)
	require.NoError(t, err)
	require.Equal(t, runID, scope.E2ERunID)
}

func TestGetUnloadListAllowsRegionScopedAuthenticatedAdminOverride(t *testing.T) {
	stub := &authorizationServiceStub{}
	implementation := &Implementation{svc: stub}
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 4, Username: "admin", Roles: auth.UserRoles{auth.UserRoleAdmin}, Regions: region.Regions{region.Astana},
	})

	_, err := implementation.GetUnloadList(ctx, connect.NewRequest(&pb.GetUnloadListRequest{Login: "victim"}))
	require.NoError(t, err)
	require.Equal(t, "victim", stub.target)
	require.True(t, stub.scope.AdminOverride)
	require.Equal(t, []int32{int32(region.Astana)}, stub.scope.RegionIDs)
	require.False(t, stub.scope.AllRegions)
}
