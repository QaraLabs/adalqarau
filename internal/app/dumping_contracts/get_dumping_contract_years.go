package dumping_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetDumpingContractsYears(
	ctx context.Context,
	_ *pb.GetDumpingContractsYearsRequest,
) (*pb.GetDumpingContractsYearsResponse, error) {
	const op = "GetDumpingContractsYears"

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

	return &pb.GetDumpingContractsYearsResponse{
		Years: years,
	}, nil
}
