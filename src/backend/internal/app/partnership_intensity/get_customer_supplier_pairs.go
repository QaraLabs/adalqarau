package partnershipintensity

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetPartnershipIntensities(
	ctx context.Context,
	req *connect.Request[pb.GetPartnershipIntensitiesRequest],
) (*connect.Response[pb.GetPartnershipIntensitiesResponse], error) {
	const op = "partnership_intensity.Implementation.GetPartnershipIntensities"

	response, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			Pagination:    req.Msg.GetPagination(),
			Sort:          req.Msg.GetSort(),
			CommonFilters: req.Msg.GetCommonFilters(),
		},
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
		impl.svc.GetCustomerSupplierPairs,
		new(analysis.CustomerSupplierPair).ToProtoSlice,
		func(pbPairs []*pb.PartnershipIntensity, page *pbshared.PageDescriptor) *pb.GetPartnershipIntensitiesResponse {
			return &pb.GetPartnershipIntensitiesResponse{
				Pairs:       pbPairs,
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
