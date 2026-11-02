package admin

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
)

func (impl *Implementation) DeleteUnload(
	ctx context.Context,
	req *connect.Request[pb.DeleteUnloadRequest],
) (*connect.Response[pb.DeleteUnloadResponse], error) {
	const op = "admin.Implementation.DeleteUnload"

	err := impl.svc.DeleteUnload(ctx, req.Msg.GetId())
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUnloadDeleteFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.DeleteUnloadResponse{
		Message: "Выгрузка успешно удалена",
	}), nil
}
