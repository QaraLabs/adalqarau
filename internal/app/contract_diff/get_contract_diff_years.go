package contract_diff

import (
	"context"

	pb_contract_diff "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetContractDiffYears(
	ctx context.Context,
	_ *pb_contract_diff.GetContractDiffYearsRequest,
) (*pb_contract_diff.GetContractDiffYearsResponse, error) {
	const op = "GetContractDiffYears"

	years, err := i.svc.GetAvailableYears(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить доступные годы для сравнения договоров",
			human_error.Internal,
		)
	}

	if len(years) == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить доступные годы для сравнения договоров",
			human_error.NotFound,
		)
	}

	return &pb_contract_diff.GetContractDiffYearsResponse{
		Years: years,
	}, nil
}
