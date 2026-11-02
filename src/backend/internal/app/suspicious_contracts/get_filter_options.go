package suspiciouscontracts

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.GetFilterOptionsRequest],
) (*connect.Response[pb.GetFilterOptionsResponse], error) {
	const op = "suspicious_contracts.Implementation.GetFilterOptions"

	years, tradeMethods, err := impl.svc.ListFilterOptions(ctx)
	if err != nil {
		return nil, apperror.Internal(err, apperror.ReasonFilterOptionsFailed)
	}
	options, err := handlers.BuildFilterOptions(ctx, op, years, tradeMethods)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.GetFilterOptionsResponse{Options: options}), nil
}
