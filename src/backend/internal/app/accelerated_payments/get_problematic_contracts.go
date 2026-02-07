package accelerated_payments

import (
	"context"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/analysis"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/accelerated_payments/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetAcceleratedPayments(
	ctx context.Context,
	req *connect.Request[pb.GetAcceleratedPaymentsRequest],
) (*connect.Response[pb.GetAcceleratedPaymentsResponse], error) {
	const op = "GetProblematicContracts"

	result, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			// Legacy fields for backward compatibility
			Page:  req.Msg.GetPage(),  //nolint:staticcheck // legacy field
			Limit: req.Msg.GetLimit(), //nolint:staticcheck // legacy field
			// New structured pagination
			Pagination:      req.Msg.GetPagination(),
			SortCriteria:    req.Msg.GetSortCriteria(),
			SearchText:      req.Msg.GetSearchText(),
			Year:            req.Msg.GetYear(),
			FaktTradeMethod: req.Msg.GetFaktTradeMethod(),
			Status:          int32(req.Msg.GetStatus()),
		},
		pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		i.svc.GetProblematicContracts,
		new(analysis.ProblematicContract).ToProtoSlice,
		func(pbContracts []*pb.AcceleratedPayment, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetAcceleratedPaymentsResponse{
				Payments:    pbContracts,
				Page:        page,
				LastUpdated: handlers.ResolveLastUpdated(ctx, i.svc.GetLastUpdatedAt, op),
			}
		},
		"Нет доступных 'Ускоренное согласование оплаты'",
	)
	if err != nil {
		return nil, err
	}

	response, ok := result.(*pb.GetAcceleratedPaymentsResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return connect.NewResponse(response), nil
}
