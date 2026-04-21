package minimal_dumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (i *Implementation) GetMinimalDumpingContracts(
	ctx context.Context,
	req *connect.Request[pb.GetMinimalDumpingContractsRequest],
) (*connect.Response[pb.GetMinimalDumpingContractsResponse], error) {
	const op = "GetMinimalDumpingContracts"

	response, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			Page:            handlers.GetLegacyPage(req.Msg),
			Limit:           handlers.GetLegacyLimit(req.Msg),
			Pagination:      req.Msg.GetPagination(),
			SortCriteria:    req.Msg.GetSortCriteria(),
			SearchText:      req.Msg.GetSearchText(),
			Year:            req.Msg.GetYear(),
			FaktTradeMethod: req.Msg.GetFaktTradeMethod(),
			Status:          int32(req.Msg.GetStatus()),
		},
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
		i.svc.GetMinimalDumpingContracts,
		new(analysis.MinimalDumpingContract).ToProtoSlice,
		func(pbContracts []*pb.MinimalDumpingContract, page *pbshared.PageDescriptor) *pb.GetMinimalDumpingContractsResponse {
			return &pb.GetMinimalDumpingContractsResponse{
				Contracts:   pbContracts,
				Page:        page,
				LastUpdated: handlers.ResolveLastUpdated(ctx, i.svc.GetLastUpdatedAt, op),
			}
		},
		"Нет доступных 'Сверх низкие демпинговые договора'",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(response), nil
}
