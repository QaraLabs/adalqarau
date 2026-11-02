package unloadexcel

import (
	"context"
	"time"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

func (impl *Implementation) GetUnloadList(
	ctx context.Context,
	req *connect.Request[pb.GetUnloadListRequest],
) (*connect.Response[pb.GetUnloadListResponse], error) {
	const op = "unload_excel.Implementation.GetUnloadList"

	scope, err := unloadAccessScope(ctx, false)
	if err != nil {
		return nil, apperror.Unauthorized(err, apperror.ReasonUserUnresolved)
	}
	targetLogin := scope.Login
	if req.Msg.GetLogin() != "" && req.Msg.GetLogin() != scope.Login {
		adminScope, scopeErr := unloadAccessScope(ctx, true)
		if scopeErr != nil {
			return nil, apperror.Unauthorized(scopeErr, apperror.ReasonUserUnresolved)
		}
		if adminScope.AdminOverride {
			scope = adminScope
			targetLogin = req.Msg.GetLogin()
		}
	}

	unloads, err := impl.svc.GetUnloadListByLogin(ctx, targetLogin, scope)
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

	return connect.NewResponse(&pb.GetUnloadListResponse{
		Unloads: unloadInfos,
	}), nil
}
