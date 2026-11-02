package acceleratedpayments

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.AcceleratedPaymentsServiceGetFilterOptionsRequest],
) (*connect.Response[pb.AcceleratedPaymentsServiceGetFilterOptionsResponse], error) {
	const op = "accelerated_payments.Implementation.GetFilterOptions"

	options, err := request.HandleFilterOptionsRequest(ctx, op, impl.svc.GetAvailableYears, impl.svc.GetAvailableFaktTradeMethods)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.AcceleratedPaymentsServiceGetFilterOptionsResponse{Options: options}), nil
}
