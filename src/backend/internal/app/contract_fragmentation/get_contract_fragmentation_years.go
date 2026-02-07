package contract_fragmentation

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/contract_fragmentation/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetContractFragmentationYears(
	ctx context.Context,
	_ *connect.Request[pb.GetContractFragmentationYearsRequest],
) (*connect.Response[pb.GetContractFragmentationYearsResponse], error) {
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

	return connect.NewResponse(&pb.GetContractFragmentationYearsResponse{Years: years}), nil
}
