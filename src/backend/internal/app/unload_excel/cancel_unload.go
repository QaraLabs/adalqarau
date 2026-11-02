package unloadexcel

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

func (impl *Implementation) CancelUnload(
	ctx context.Context,
	req *connect.Request[pb.CancelUnloadRequest],
) (*connect.Response[pb.CancelUnloadResponse], error) {
	const op = "unload_excel.Implementation.CancelUnload"

	if req.Msg.GetUnloadId() == 0 {
		impl.logger.ErrorContext(ctx, "Missing unload ID in CancelUnloadRequest")
		return nil, apperror.BadRequest(nil, apperror.ReasonUnloadIDRequired)
	}

	scope, err := unloadAccessScope(ctx, true)
	if err != nil {
		return nil, apperror.Unauthorized(err, apperror.ReasonUserUnresolved)
	}

	err = impl.svc.CancelUnload(ctx, req.Msg.GetUnloadId(), scope)
	if err != nil {
		if errors.Is(err, export.ErrUnloadNotFound) {
			return nil, apperror.NotFound(err, apperror.ReasonUnloadNotFound)
		}
		impl.logger.ErrorContext(ctx, "Failed to cancel unload", logging.WithError(err))
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUnloadCancelFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.CancelUnloadResponse{}), nil
}
