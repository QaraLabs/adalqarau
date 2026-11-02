package contractsumincrease

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func (impl *Implementation) GetContractSumIncreases(
	ctx context.Context,
	req *connect.Request[pb.GetContractSumIncreasesRequest],
) (*connect.Response[pb.GetContractSumIncreasesResponse], error) {
	const op = "contract_sum_increase.Implementation.GetContractSumIncreases"

	list, err := request.ListIndicator(ctx, impl.logger, impl.svc, request.FilterRequest{
		Operation:     op,
		Pagination:    req.Msg.GetPagination(),
		Sort:          req.Msg.GetSort(),
		CommonFilters: req.Msg.GetCommonFilters(),
		Indicator:     pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
	})
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.GetContractSumIncreasesResponse{
		ContractSumIncreases: toProtoContractDiffs(list.Items),
		Page:                 list.Page,
		LastUpdated:          list.LastUpdated,
	}), nil
}
