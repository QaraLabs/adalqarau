package minimal_dumping_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetMinimalDumpingContractsYears(
	ctx context.Context,
	_ *pb.GetMinimalDumpingContractsYearsRequest,
) (*pb.GetMinimalDumpingContractsYearsResponse, error) {
	const op = "GetMinimalDumpingContractsYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pb.GetMinimalDumpingContractsYearsResponse {
			return &pb.GetMinimalDumpingContractsYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
