package unloadexcel

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (impl *Implementation) CancelUnload(
	ctx context.Context,
	req *connect.Request[pb.CancelUnloadRequest],
) (*connect.Response[pb.CancelUnloadResponse], error) {
	const op = "unload_excel.Implementation.CancelUnload"

	if req.Msg.GetUnloadId() == 0 {
		logger.Error(ctx, "Missing unload ID in CancelUnloadRequest")
		return nil, human_error.BadRequest(nil, "ID выгрузки должен быть указан")
	}

	scope, err := unloadAccessScope(ctx, true)
	if err != nil {
		return nil, human_error.Unauthorized(err, "Не удалось определить пользователя")
	}

	err = impl.svc.CancelUnload(ctx, req.Msg.GetUnloadId(), scope)
	if err != nil {
		if errors.Is(err, export.ErrUnloadNotFound) {
			return nil, human_error.NotFound(err, "Выгрузка не найдена")
		}
		logger.Error(ctx, "Failed to cancel unload", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось отменить выгрузку. Попробуйте позже.",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.CancelUnloadResponse{}), nil
}
