package super_dumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetSuperDumpingContracts(
	ctx context.Context,
	req *connect.Request[pb.GetSuperDumpingContractsRequest],
) (*connect.Response[pb.GetSuperDumpingContractsResponse], error) {
	const op = "super_dumping.Implementation.GetSuperDumpingContracts"

	page, limit := handlers.LegacyPageAndLimit(req.Msg)
	response, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			Page:            page,
			Limit:           limit,
			Pagination:      req.Msg.GetPagination(),
			SortCriteria:    req.Msg.GetSortCriteria(),
			SearchText:      req.Msg.GetSearchText(),
			Year:            req.Msg.GetYear(),
			FaktTradeMethod: req.Msg.GetFaktTradeMethod(),
			Status:          int32(req.Msg.GetStatus()),
		},
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		impl.svc.GetDumpingContracts,
		new(analysis.DumpingContract).ToProtoSlice,
		func(pbContracts []*pb.SuperDumpingContract, page *pbshared.PageDescriptor) *pb.GetSuperDumpingContractsResponse {
			return &pb.GetSuperDumpingContractsResponse{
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
