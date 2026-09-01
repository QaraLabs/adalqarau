package unloadexcel

import (
	"context"
	"time"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (impl *Implementation) GetUnloadList(
	ctx context.Context,
	req *connect.Request[pb.GetUnloadListRequest],
) (*connect.Response[pb.GetUnloadListResponse], error) {
	const op = "unload_excel.Implementation.GetUnloadList"

	scope, err := unloadAccessScope(ctx, false)
	if err != nil {
		return nil, human_error.Unauthorized(err, "Не удалось определить пользователя")
	}
	targetLogin := scope.Login
	if req.Msg.GetLogin() != "" && req.Msg.GetLogin() != scope.Login {
		adminScope, scopeErr := unloadAccessScope(ctx, true)
		if scopeErr != nil {
			return nil, human_error.Unauthorized(scopeErr, "Не удалось определить пользователя")
		}
		if adminScope.AdminOverride {
			scope = adminScope
			targetLogin = req.Msg.GetLogin()
		}
	}

	unloads, err := impl.svc.GetUnloadListByLogin(ctx, targetLogin, scope)
	if err != nil {
		logger.Error(ctx, "Failed to retrieve unload list", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список выгрузок. Попробуйте позже.",
			human_error.Internal,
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
