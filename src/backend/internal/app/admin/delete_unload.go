package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) DeleteUnload(
	ctx context.Context,
	req *connect.Request[pb.DeleteUnloadRequest],
) (*connect.Response[pb.DeleteUnloadResponse], error) {
	const op = "admin.Implementation.DeleteUnload"

	err := impl.svc.DeleteUnload(ctx, req.Msg.GetId())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось удалить выгрузку",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.DeleteUnloadResponse{
		Message: "Выгрузка успешно удалена",
	}), nil
}
