package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetProblematicContractsYears(
	ctx context.Context,
	_ *pb.GetProblematicContractsYearsRequest,
) (*pb.GetProblematicContractsYearsResponse, error) {
	const op = "GetProblematicContractsYears"

	years, err := i.svc.GetAvailableYears(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить доступные годы",
			human_error.Internal,
		)
	}

	if len(years) == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Нет доступных годов",
			human_error.NotFound,
		)
	}

	return &pb.GetProblematicContractsYearsResponse{
		Years: years,
	}, nil
}
