package accelerated_payments

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/accelerated_payments/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetAcceleratedPaymentsFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetAcceleratedPaymentsFaktTradeMethodsRequest,
) (*pb.GetAcceleratedPaymentsFaktTradeMethodsResponse, error) {
	const op = "GetProblematicContractsFaktTradeMethods"

	return handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		i.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetAcceleratedPaymentsFaktTradeMethodsResponse {
			return &pb.GetAcceleratedPaymentsFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
}
