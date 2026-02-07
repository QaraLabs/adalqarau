package accelerated_payments

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/accelerated_payments/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) GetAcceleratedPaymentsYears(
	ctx context.Context,
	_ *connect.Request[pb.GetAcceleratedPaymentsYearsRequest],
) (*connect.Response[pb.GetAcceleratedPaymentsYearsResponse], error) {
	const op = "GetProblematicContractsYears"

	resp, err := handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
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
