package acceleratedpayments

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetAcceleratedPayments(
	ctx context.Context,
	req *connect.Request[pb.GetAcceleratedPaymentsRequest],
) (*connect.Response[pb.GetAcceleratedPaymentsResponse], error) {
	const op = "accelerated_payments.Implementation.GetAcceleratedPayments"

	list, err := handlers.ListIndicator(ctx, impl.logger, impl.svc, handlers.FilterRequest{
		Operation:     op,
		Pagination:    req.Msg.GetPagination(),
		Sort:          req.Msg.GetSort(),
		CommonFilters: req.Msg.GetCommonFilters(),
		Indicator:     pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
	})
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.GetAcceleratedPaymentsResponse{
		Payments:    toProtoProblematicContracts(list.Items),
		Page:        list.Page,
		LastUpdated: list.LastUpdated,
	}), nil
}
