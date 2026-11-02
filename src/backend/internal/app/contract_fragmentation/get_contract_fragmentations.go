package contractfragmentation

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetContractFragmentations(
	ctx context.Context,
	req *connect.Request[pb.GetContractFragmentationsRequest],
) (*connect.Response[pb.GetContractFragmentationsResponse], error) {
	const op = "contract_fragmentation.Implementation.GetContractFragmentations"

	filter, err := handlers.IndicatorFilter(ctx, handlers.FilterRequest{
		Operation:     op,
		Pagination:    req.Msg.GetPagination(),
		Sort:          req.Msg.GetSort(),
		CommonFilters: req.Msg.GetCommonFilters(),
		Indicator:     pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		TruCode:       req.Msg.GetTruCode(),
	})
	if err != nil {
		return nil, err
	}
	filter.ExactID = req.Msg.ExactId
	items, total, err := impl.svc.GetContractFragmentations(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(op, err, "Не удалось получить контракты", human_error.Internal)
	}

	return connect.NewResponse(&pb.GetContractFragmentationsResponse{
		ContractFragmentations: toProtoContractFragmentations(items),
		Page:                   handlers.BuildPageDescriptor(total, &filter),
		LastUpdated:            handlers.ResolveLastUpdated(ctx, impl.svc.GetLastUpdatedAt, op),
	}), nil
}
