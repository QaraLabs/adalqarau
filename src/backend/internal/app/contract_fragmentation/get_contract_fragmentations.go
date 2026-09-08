package contractfragmentation

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetContractFragmentations(
	ctx context.Context,
	req *connect.Request[pb.GetContractFragmentationsRequest],
) (*connect.Response[pb.GetContractFragmentationsResponse], error) {
	const op = "contract_fragmentation.Implementation.GetContractFragmentations"

	response, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			Pagination:    req.Msg.GetPagination(),
			Sort:          req.Msg.GetSort(),
			CommonFilters: req.Msg.GetCommonFilters(),
			TruCode:       req.Msg.GetTruCode(),
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		func(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ContractFragmentation, int, error) {
			filter.ExactID = req.Msg.ExactId
			return impl.svc.GetContractFragmentations(ctx, filter)
		},
		toProtoContractFragmentations,
		func(pbItems []*pb.ContractFragmentation, page *pbshared.PageDescriptor) *pb.GetContractFragmentationsResponse {
			return &pb.GetContractFragmentationsResponse{
				ContractFragmentations: pbItems,
				Page:                   page,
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
