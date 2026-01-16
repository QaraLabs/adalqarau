package super_dumping

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/super_dumping/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetSuperDumpingYears(
	ctx context.Context,
	_ *pb.GetSuperDumpingYearsRequest,
) (*pb.GetSuperDumpingYearsResponse, error) {
	const op = "GetDumpingContractsYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pb.GetSuperDumpingYearsResponse {
			return &pb.GetSuperDumpingYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
