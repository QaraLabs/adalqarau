package acceleratedpayments

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/accelerated_payments/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetAcceleratedPaymentsYears(
	ctx context.Context,
	_ *connect.Request[pb.GetAcceleratedPaymentsYearsRequest],
) (*connect.Response[pb.GetAcceleratedPaymentsYearsResponse], error) {
	const op = "accelerated_payments.Implementation.GetAcceleratedPaymentsYears"

	resp, err := handlers.HandleYearsRequestOrEmpty(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		func(years []int32) *pb.GetAcceleratedPaymentsYearsResponse {
			return &pb.GetAcceleratedPaymentsYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
