package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
)

func (i *Implementation) DownloadUnload(
	ctx context.Context,
	req *pb.DownloadUnloadRequest,
) (*pb.DownloadUnloadResponse, error) {
	const op = "DownloadUnload"

	if req.GetUnloadId() == 0 {
		logger.Error(ctx, "Missing unload ID in DownloadUnloadRequest")
		return nil, human_error.BadRequest(nil, "ID выгрузки должен быть указан")
	}

	url, err := i.svc.GetDownloadURL(ctx, req.GetUnloadId())
	if err != nil {
		logger.Error(ctx, "Failed to generate download URL", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось создать ссылку для скачивания. Попробуйте позже.",
			human_error.Internal,
		)
	}

	return &pb.DownloadUnloadResponse{
		Url: url,
	}, nil
}
