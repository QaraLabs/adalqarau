// Package rpc adapts Connect requests to the analytics service packages and maps their
// results to protobuf.
package rpc

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/build"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/ingest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
)

// toConnectError maps a package error to the Connect code a caller can act
// on. Unrecognized errors are internal: their text is logged, not returned,
// because it may contain SQL.
func toConnectError(ctx context.Context, logger *slog.Logger, procedure string, err error) error {
	code := connect.CodeInternal
	switch {
	case errors.Is(err, ingest.ErrInvalid), errors.Is(err, build.ErrInvalid),
		errors.Is(err, query.ErrInvalid), errors.Is(err, module.ErrInvalid):
		code = connect.CodeInvalidArgument
	case errors.Is(err, query.ErrScope):
		code = connect.CodePermissionDenied
	case errors.Is(err, build.ErrNotFound):
		code = connect.CodeNotFound
	case errors.Is(err, build.ErrNotOpen), errors.Is(err, build.ErrPrerequisite),
		errors.Is(err, build.ErrIncomplete), errors.Is(err, build.ErrNothingPublished):
		code = connect.CodeFailedPrecondition
	case errors.Is(err, build.ErrStepRunning):
		code = connect.CodeAborted
	case errors.Is(err, context.Canceled):
		code = connect.CodeCanceled
	case errors.Is(err, context.DeadlineExceeded):
		code = connect.CodeDeadlineExceeded
	}

	if code == connect.CodeInternal {
		logger.ErrorContext(ctx, "request failed",
			slog.String("procedure", procedure), slog.String("error", err.Error()))
		return connect.NewError(code, errors.New("internal error"))
	}
	return connect.NewError(code, err)
}
