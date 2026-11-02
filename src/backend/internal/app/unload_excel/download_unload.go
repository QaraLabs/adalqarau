package unloadexcel

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (impl *Implementation) DownloadUnload(
	ctx context.Context,
	req *connect.Request[pb.DownloadUnloadRequest],
) (*connect.Response[pb.DownloadUnloadResponse], error) {
	const op = "unload_excel.Implementation.DownloadUnload"

	if req.Msg.GetUnloadId() == 0 {
		logger.Error(ctx, "Missing unload ID in DownloadUnloadRequest")
		return nil, apperror.BadRequest(nil, apperror.ReasonUnloadIDRequired)
	}

	scope, err := unloadAccessScope(ctx, true)
	if err != nil {
		return nil, apperror.Unauthorized(err, apperror.ReasonUserUnresolved)
	}

	url, err := impl.svc.GetDownloadURL(ctx, req.Msg.GetUnloadId(), scope)
	if err != nil {
		if errors.Is(err, export.ErrUnloadNotFound) {
			return nil, apperror.NotFound(err, apperror.ReasonUnloadNotFound)
		}
		logger.Error(ctx, "Failed to generate download URL", logger.WithError(err))
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUnloadDownloadFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.DownloadUnloadResponse{
		Url: url,
	}), nil
}
