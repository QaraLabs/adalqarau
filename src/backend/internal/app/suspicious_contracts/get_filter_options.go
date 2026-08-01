package suspiciouscontracts

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.GetFilterOptionsRequest],
) (*connect.Response[pb.GetFilterOptionsResponse], error) {
	const op = "suspicious_contracts.Implementation.GetFilterOptions"

	years, tradeMethods, err := impl.svc.ListFilterOptions(ctx)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить доступные фильтры")
	}
	options, err := handlers.BuildFilterOptions(ctx, op, years, tradeMethods)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.GetFilterOptionsResponse{Options: options}), nil
}
