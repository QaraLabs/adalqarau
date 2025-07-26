package minimal_dumping_contracts

import (
	"context"
	"fmt"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetMinimalDumpingContractsFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetMinimalDumpingContractsFaktTradeMethodsRequest,
) (*pb.GetMinimalDumpingContractsFaktTradeMethodsResponse, error) {
	const op = "GetContractDiffFaktTradeMethods"

	methods, err := i.svc.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить методы закупок 'Сверх низкие демпинговые договора'",
			human_error.Internal,
		)
	}

	if len(methods) == 0 {
		return nil, human_error.NotFound(
			fmt.Errorf("%s: no fakt trade methods found", op),
			"Не удалось найти методы закупок 'Сверх низкие демпинговые договора'",
		)
	}

	return &pb.GetMinimalDumpingContractsFaktTradeMethodsResponse{
		FaktTradeMethods: methods,
	}, nil
}
