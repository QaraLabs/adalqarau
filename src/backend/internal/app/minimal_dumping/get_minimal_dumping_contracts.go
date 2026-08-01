package minimaldumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetMinimalDumpingContracts(
	ctx context.Context,
	req *connect.Request[pb.GetMinimalDumpingContractsRequest],
) (*connect.Response[pb.GetMinimalDumpingContractsResponse], error) {
	const op = "minimal_dumping.Implementation.GetMinimalDumpingContracts"

	response, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			Pagination:    req.Msg.GetPagination(),
			Sort:          req.Msg.GetSort(),
			CommonFilters: req.Msg.GetCommonFilters(),
		},
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
		impl.svc.GetMinimalDumpingContracts,
		new(analysis.MinimalDumpingContract).ToProtoSlice,
		func(pbContracts []*pb.MinimalDumpingContract, page *pbshared.PageDescriptor) *pb.GetMinimalDumpingContractsResponse {
			return &pb.GetMinimalDumpingContractsResponse{
				Contracts:   pbContracts,
				Page:        page,
				LastUpdated: handlers.ResolveLastUpdated(ctx, impl.svc.GetLastUpdatedAt, op),
			}
		},
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(response), nil
}
