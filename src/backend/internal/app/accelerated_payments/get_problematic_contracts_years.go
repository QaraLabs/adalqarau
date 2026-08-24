package acceleratedpayments

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.AcceleratedPaymentsServiceGetFilterOptionsRequest],
) (*connect.Response[pb.AcceleratedPaymentsServiceGetFilterOptionsResponse], error) {
	const op = "accelerated_payments.Implementation.GetFilterOptions"

	resp, err := handlers.HandleFilterOptionsRequest(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		impl.svc.GetAvailableFaktTradeMethods,
		func(options *pbshared.FilterOptions) *pb.AcceleratedPaymentsServiceGetFilterOptionsResponse {
			return &pb.AcceleratedPaymentsServiceGetFilterOptionsResponse{Options: options}
		},
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
