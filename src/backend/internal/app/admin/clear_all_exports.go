package admin

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) ClearAllExports(
	ctx context.Context,
	_ *connect.Request[pb.ClearAllExportsRequest],
) (*connect.Response[pb.ClearAllExportsResponse], error) {
	const op = "admin.Implementation.ClearAllExports"

	deletedFiles, err := impl.svc.ClearAllExports(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось очистить выгрузки и отчеты",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.ClearAllExportsResponse{
		Message:      fmt.Sprintf("Очистка завершена, удалено файлов: %d", deletedFiles),
		DeletedFiles: deletedFiles,
	}), nil
}
