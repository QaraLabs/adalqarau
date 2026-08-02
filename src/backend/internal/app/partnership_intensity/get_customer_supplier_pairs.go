package partnershipintensity

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetPartnershipIntensities(
	ctx context.Context,
	req *connect.Request[pb.GetPartnershipIntensitiesRequest],
) (*connect.Response[pb.GetPartnershipIntensitiesResponse], error) {
	const op = "partnership_intensity.Implementation.GetPartnershipIntensities"
	if err := validatePartnershipFilters(req.Msg.GetCommonFilters()); err != nil {
		return nil, human_error.BadRequest(err, "Эти фильтры недоступны для годового показателя партнёрства")
	}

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

func validatePartnershipFilters(filters *pbshared.CommonFilters) error {
	if len(filters.GetMonths()) > 0 || len(filters.GetTradeMethods()) > 0 {
		return errors.New("month and trade method filters require a segmented partnership read model")
	}
	search := filters.GetSearch()
	if search.GetContractId() != "" || search.GetTenderId() != "" {
		return errors.New("contract and tender filters are not represented by annual partnership rows")
	}
	return nil
}
