package contract_sum_increase

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetContractSumIncreases(
	ctx context.Context,
	req *connect.Request[pb.GetContractSumIncreasesRequest],
) (*connect.Response[pb.GetContractSumIncreasesResponse], error) {
	const op = "contract_sum_increase.Implementation.GetContractSumIncreases"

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
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		impl.svc.GetContractDiffs,
		new(analysis.ContractDiff).ToProtoSlice,
		func(pbContractDiffs []*pb.ContractSumIncrease, page *pbshared.PageDescriptor) *pb.GetContractSumIncreasesResponse {
			return &pb.GetContractSumIncreasesResponse{
				ContractSumIncreases: pbContractDiffs,
				Page:                 page,
				LastUpdated: handlers.ResolveLastUpdated(
					ctx,
					impl.svc.GetLastUpdatedAt,
					op,
				),
			}
		},
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(response), nil
}
