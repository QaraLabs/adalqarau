package minimaldumping

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetMinimalDumpingContracts(
	ctx context.Context,
	req *connect.Request[pb.GetMinimalDumpingContractsRequest],
) (*connect.Response[pb.GetMinimalDumpingContractsResponse], error) {
	const op = "minimal_dumping.Implementation.GetMinimalDumpingContracts"

	filter, err := handlers.IndicatorFilter(ctx, handlers.FilterRequest{
		Operation:     op,
		Pagination:    req.Msg.GetPagination(),
		Sort:          req.Msg.GetSort(),
		CommonFilters: req.Msg.GetCommonFilters(),
		Indicator:     pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
	})
	if err != nil {
		return nil, err
	}
	contracts, total, err := impl.svc.GetMinimalDumpingContracts(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(op, err, "Не удалось получить контракты", human_error.Internal)
	}

	return connect.NewResponse(&pb.GetMinimalDumpingContractsResponse{
		Contracts:   toProtoMinimalDumpingContracts(contracts),
		Page:        handlers.BuildPageDescriptor(total, &filter),
		LastUpdated: handlers.ResolveLastUpdated(ctx, impl.svc.GetLastUpdatedAt, op),
	}), nil
}
