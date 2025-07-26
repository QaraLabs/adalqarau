package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetProblematicContractsFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetProblematicContractsFaktTradeMethodsRequest,
) (*pb.GetProblematicContractsFaktTradeMethodsResponse, error) {
	const op = "GetProblematicContractsFaktTradeMethods"

	faktTradeMethods, err := i.svc.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить доступные методы закупок",
			human_error.Internal,
		)
	}

	if len(faktTradeMethods) == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Нет доступных методов закупок",
			human_error.NotFound,
		)
	}

	return &pb.GetProblematicContractsFaktTradeMethodsResponse{
		FaktTradeMethods: faktTradeMethods,
	}, nil
}
