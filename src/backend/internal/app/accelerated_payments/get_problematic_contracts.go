package accelerated_payments

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/accelerated_payments/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetAcceleratedPayments(
	ctx context.Context,
	req *connect.Request[pb.GetAcceleratedPaymentsRequest],
) (*connect.Response[pb.GetAcceleratedPaymentsResponse], error) {
	const op = "accelerated_payments.Implementation.GetAcceleratedPayments"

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
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		impl.svc.GetProblematicContracts,
		new(analysis.ProblematicContract).ToProtoSlice,
		func(pbContracts []*pb.AcceleratedPayment, page *pbshared.PageDescriptor) *pb.GetAcceleratedPaymentsResponse {
			return &pb.GetAcceleratedPaymentsResponse{
				Payments:    pbContracts,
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
