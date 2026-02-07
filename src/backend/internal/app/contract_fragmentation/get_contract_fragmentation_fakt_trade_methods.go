package contract_fragmentation

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/contract_fragmentation/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetContractFragmentationFaktTradeMethods(
	ctx context.Context,
	_ *connect.Request[pb.GetContractFragmentationFaktTradeMethodsRequest],
) (*connect.Response[pb.GetContractFragmentationFaktTradeMethodsResponse], error) {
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

	return connect.NewResponse(
		&pb.GetContractFragmentationFaktTradeMethodsResponse{FaktTradeMethods: methods},
	), nil
}
