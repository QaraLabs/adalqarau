package unloadexcel

import (
	"context"
	"time"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

func (impl *Implementation) GetAllUnloadList(
	ctx context.Context,
	_ *connect.Request[pb.GetAllUnloadListRequest],
) (*connect.Response[pb.GetAllUnloadListResponse], error) {
	const op = "unload_excel.Implementation.GetAllUnloadList"

	scope, err := unloadAccessScope(ctx, true)
	if err != nil {
		return nil, apperror.Unauthorized(err, apperror.ReasonUserUnresolved)
	}
	if !scope.AdminOverride {
		return nil, apperror.AccessDenied(nil, apperror.ReasonAdminOnly)
	}

	unloads, err := impl.svc.GetUnloadList(ctx, scope)
	if err != nil {
		impl.logger.ErrorContext(ctx, "Failed to retrieve unload list", logging.WithError(err))
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUnloadListFailed,
			apperror.Internal,
		)
	}

	var unloadInfos []*pb.UnloadInfo
	now := time.Now()
	for _, unload := range unloads {
		unloadInfos = append(unloadInfos, unloadToProto(unload, now))
	}

	return connect.NewResponse(&pb.GetAllUnloadListResponse{
		Unloads: unloadInfos,
	}), nil
}
