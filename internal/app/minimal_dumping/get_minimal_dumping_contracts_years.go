package minimal_dumping

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetMinimalDumpingYears(
	ctx context.Context,
	_ *pb.GetMinimalDumpingYearsRequest,
) (*pb.GetMinimalDumpingYearsResponse, error) {
	const op = "GetMinimalDumpingContractsYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pb.GetMinimalDumpingYearsResponse {
			return &pb.GetMinimalDumpingYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
