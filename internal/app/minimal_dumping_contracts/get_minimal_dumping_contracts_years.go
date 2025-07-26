package minimal_dumping_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetMinimalDumpingContractsYears(
	ctx context.Context,
	_ *pb.GetMinimalDumpingContractsYearsRequest,
) (*pb.GetMinimalDumpingContractsYearsResponse, error) {
	const op = "GetMinimalDumpingContractsYears"

	years, err := i.svc.GetAvailableYears(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить доступные годы для 'Сверх низкие демпинговые договора'",
			human_error.Internal,
		)
	}

	if len(years) == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить доступные годы для 'Сверх низкие демпинговые договора'",
			human_error.NotFound,
		)
	}

	return &pb.GetMinimalDumpingContractsYearsResponse{
		Years: years,
	}, nil
}
