package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetProblematicContractsYears(
	ctx context.Context,
	_ *pb.GetProblematicContractsYearsRequest,
) (*pb.GetProblematicContractsYearsResponse, error) {
	const op = "GetProblematicContractsYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pb.GetProblematicContractsYearsResponse {
			return &pb.GetProblematicContractsYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
