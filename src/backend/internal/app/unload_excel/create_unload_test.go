package unloadexcel

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type createUnloadServiceStub struct {
	created []export.Unload
}

func (s *createUnloadServiceStub) CreateUnload(_ context.Context, unload export.Unload) (int64, error) {
	s.created = append(s.created, unload)
	return 42, nil
}
func (*createUnloadServiceStub) CancelUnload(context.Context, int64, export.AccessScope) error {
	return nil
}
func (*createUnloadServiceStub) GetUnloadList(context.Context, export.AccessScope) ([]export.Unload, error) {
	return nil, nil
}
func (*createUnloadServiceStub) GetUnloadListByLogin(context.Context, string, export.AccessScope) ([]export.Unload, error) {
	return nil, nil
}
func (*createUnloadServiceStub) GetDownloadURL(context.Context, int64, export.AccessScope) (string, error) {
	return "", nil
}

func TestCreateUnloadBuildsExportFilterWithExtendedLimit(t *testing.T) {
	t.Parallel()

	svc := &createUnloadServiceStub{}
	impl := &Implementation{svc: svc}
	ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 1, Username: "author", Regions: region.Regions{2, 4}, Roles: auth.UserRoles{auth.UserRoleUser},
	})

	resp, err := impl.CreateUnload(ctx, connect.NewRequest(&pb.CreateUnloadRequest{
		Author: "author", Indicator: pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE,
		Request: &pb.Request{Page: 3, Limit: 4000, Year: 2024},
	}))

	require.NoError(t, err)
	assert.Equal(t, int64(42), resp.Msg.GetUnloadId())
	require.Len(t, svc.created, 1)
	assert.Equal(t, int32(4000), svc.created[0].Request.Limit)
	assert.Equal(t, int32(8000), svc.created[0].Request.Offset)
	assert.Equal(t, region.Regions{2, 4}, svc.created[0].Request.Regions)
}

func TestBuildCreateUnloadFilterLimitBoundaries(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		requestedLimit int32
		wantLimit      int32
		wantOffset     int32
	}{
		{requestedLimit: 1000, wantLimit: 1000, wantOffset: 2000},
		{requestedLimit: 1001, wantLimit: 1001, wantOffset: 2002},
		{requestedLimit: 4000, wantLimit: 4000, wantOffset: 8000},
		{requestedLimit: 4001, wantLimit: 1000, wantOffset: 2000},
	} {
		request := &pb.CreateUnloadRequest{
			Indicator: pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE,
			Request:   &pb.Request{Page: 3, Limit: tc.requestedLimit, Year: 2024},
		}

		filter, err := buildCreateUnloadFilter(t.Context(), request, region.Regions{7})

		require.NoError(t, err)
		assert.Equal(t, tc.wantLimit, filter.Limit)
		assert.Equal(t, tc.wantOffset, filter.Offset)
		assert.Equal(t, region.Regions{7}, filter.Regions)
	}
}

func TestCreateUnloadRejectsViewerAndAuthorMismatchBeforeQueueing(t *testing.T) {
	t.Parallel()

	validRequest := func() *connect.Request[pb.CreateUnloadRequest] {
		return connect.NewRequest(&pb.CreateUnloadRequest{
			Author: "author", Indicator: pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE,
			Request: &pb.Request{Page: 1, Limit: 20, Year: 2024},
		})
	}

	for _, tc := range []struct {
		name string
		info context_info.ContextInfo
	}{
		{name: "viewer", info: context_info.ContextInfo{UserID: 1, Username: "author", Regions: region.Regions{}, Roles: auth.UserRoles{auth.UserRoleViewer}}},
		{name: "author mismatch", info: context_info.ContextInfo{UserID: 1, Username: "other", Regions: region.Regions{}, Roles: auth.UserRoles{auth.UserRoleUser}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := &createUnloadServiceStub{}
			impl := &Implementation{svc: svc}
			ctx := context_info.SetContextInfo(t.Context(), tc.info)

			_, err := impl.CreateUnload(ctx, validRequest())

			require.Error(t, err)
			assert.Empty(t, svc.created)
		})
	}
}
