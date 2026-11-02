package contractsumincrease

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetContractSumIncreases(
	ctx context.Context,
	req *connect.Request[pb.GetContractSumIncreasesRequest],
) (*connect.Response[pb.GetContractSumIncreasesResponse], error) {
	const op = "contract_sum_increase.Implementation.GetContractSumIncreases"

	filter, err := handlers.IndicatorFilter(ctx, handlers.FilterRequest{
		Operation:     op,
		Pagination:    req.Msg.GetPagination(),
		Sort:          req.Msg.GetSort(),
		CommonFilters: req.Msg.GetCommonFilters(),
		Indicator:     pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
	})
	if err != nil {
		return nil, err
	}
	diffs, total, err := impl.svc.GetContractDiffs(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(op, err, "Не удалось получить контракты", human_error.Internal)
	}

	return connect.NewResponse(&pb.GetContractSumIncreasesResponse{
		ContractSumIncreases: toProtoContractDiffs(diffs),
		Page:                 handlers.BuildPageDescriptor(total, &filter),
		LastUpdated:          handlers.ResolveLastUpdated(ctx, impl.svc.GetLastUpdatedAt, op),
	}), nil
}
