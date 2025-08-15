package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
)

func (i *Implementation) CancelUnload(
	ctx context.Context,
	req *pb.CancelUnloadRequest,
) (*pb.CancelUnloadResponse, error) {
	const op = "CancelUnload"

	if req.GetUnloadId() == 0 {
		logger.Error(ctx, "Missing unload ID in CancelUnloadRequest")
		return nil, human_error.BadRequest(nil, "ID выгрузки должен быть указан")
	}

	err := i.svc.CancelUnload(ctx, req.GetUnloadId())
	if err != nil {
		logger.Error(ctx, "Failed to cancel unload", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось отменить выгрузку. Попробуйте позже.",
			human_error.Internal,
		)
	}

	return &pb.CancelUnloadResponse{}, nil
}
