package accelerated_payments

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/accelerated_payments/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetAcceleratedPaymentsYears(
	ctx context.Context,
	_ *pb.GetAcceleratedPaymentsYearsRequest,
) (*pb.GetAcceleratedPaymentsYearsResponse, error) {
	const op = "GetProblematicContractsYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pb.GetAcceleratedPaymentsYearsResponse {
			return &pb.GetAcceleratedPaymentsYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
