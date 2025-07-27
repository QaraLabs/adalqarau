package dumping_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetDumpingContractsYears(
	ctx context.Context,
	_ *pb.GetDumpingContractsYearsRequest,
) (*pb.GetDumpingContractsYearsResponse, error) {
	const op = "GetDumpingContractsYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pb.GetDumpingContractsYearsResponse {
			return &pb.GetDumpingContractsYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
