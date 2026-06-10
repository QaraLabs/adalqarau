package unloadexcel

import (
	"context"

	"connectrpc.com/connect"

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

	err := impl.svc.CancelUnload(ctx, req.Msg.GetUnloadId())
	if err != nil {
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
