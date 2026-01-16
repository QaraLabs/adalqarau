package contract_fragmentation

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_fragmentation/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetContractFragmentationYears(
	ctx context.Context,
	_ *pb.GetContractFragmentationYearsRequest,
) (*pb.GetContractFragmentationYearsResponse, error) {
	const op = "GetContractFragmentationYears"

	years, err := i.svc.GetAvailableYears(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить доступные годы",
			human_error.Internal,
		)
	}

	return &pb.GetContractFragmentationYearsResponse{Years: years}, nil
}
