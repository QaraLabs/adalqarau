package admin

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
)

func (impl *Implementation) ClearAllExports(
	ctx context.Context,
	_ *connect.Request[pb.ClearAllExportsRequest],
) (*connect.Response[pb.ClearAllExportsResponse], error) {
	const op = "admin.Implementation.ClearAllExports"

	deletedFiles, err := impl.svc.ClearAllExports(ctx)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonExportsClearFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.ClearAllExportsResponse{
		Message:      fmt.Sprintf("Очистка завершена, удалено файлов: %d", deletedFiles),
		DeletedFiles: deletedFiles,
	}), nil
}
