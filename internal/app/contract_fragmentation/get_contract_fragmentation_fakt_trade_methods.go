package contract_fragmentation

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_fragmentation/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetContractFragmentationFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetContractFragmentationFaktTradeMethodsRequest,
) (*pb.GetContractFragmentationFaktTradeMethodsResponse, error) {
	const op = "GetContractFragmentationFaktTradeMethods"

	methods, err := i.svc.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить доступные способы закупок",
			human_error.Internal,
		)
	}

	return &pb.GetContractFragmentationFaktTradeMethodsResponse{FaktTradeMethods: methods}, nil
}
