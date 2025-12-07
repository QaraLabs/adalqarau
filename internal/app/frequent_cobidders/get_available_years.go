package frequent_cobidders

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/frequent_cobidders/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetAvailableYears(
	ctx context.Context,
	_ *pb.GetAvailableYearsRequest,
) (*pb.GetAvailableYearsResponse, error) {
	const op = "GetAvailableYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pb.GetAvailableYearsResponse {
			return &pb.GetAvailableYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
