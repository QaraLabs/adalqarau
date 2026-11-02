package contractfragmentation

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func (impl *Implementation) GetContractFragmentations(
	ctx context.Context,
	req *connect.Request[pb.GetContractFragmentationsRequest],
) (*connect.Response[pb.GetContractFragmentationsResponse], error) {
	const op = "contract_fragmentation.Implementation.GetContractFragmentations"

	list, err := request.ListIndicator(ctx, impl.logger, impl.svc, request.FilterRequest{
		Operation:     op,
		Pagination:    req.Msg.GetPagination(),
		Sort:          req.Msg.GetSort(),
		CommonFilters: req.Msg.GetCommonFilters(),
		Indicator:     pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		TruCode:       req.Msg.GetTruCode(),
		ExactID:       req.Msg.ExactId,
	})
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.GetContractFragmentationsResponse{
		ContractFragmentations: toProtoContractFragmentations(list.Items),
		Page:                   list.Page,
		LastUpdated:            list.LastUpdated,
	}), nil
}
