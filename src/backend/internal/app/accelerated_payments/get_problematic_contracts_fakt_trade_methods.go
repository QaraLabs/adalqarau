package accelerated_payments

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/accelerated_payments/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetAcceleratedPaymentsFaktTradeMethods(
	ctx context.Context,
	_ *connect.Request[pb.GetAcceleratedPaymentsFaktTradeMethodsRequest],
) (*connect.Response[pb.GetAcceleratedPaymentsFaktTradeMethodsResponse], error) {
	const op = "accelerated_payments.Implementation.GetAcceleratedPaymentsFaktTradeMethods"

	resp, err := handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		impl.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetAcceleratedPaymentsFaktTradeMethodsResponse {
			return &pb.GetAcceleratedPaymentsFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
