package contract_diff

import (
	"context"
	"fmt"

	pb_contract_diff "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetContractDiffFaktTradeMethods(
	ctx context.Context,
	_ *pb_contract_diff.GetContractDiffFaktTradeMethodsRequest,
) (*pb_contract_diff.GetContractDiffFaktTradeMethodsResponse, error) {
	const op = "GetContractDiffFaktTradeMethods"

	faktTradeMethods, err := i.svc.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить методы закупок 'Увеличение суммы договора'",
			human_error.Internal,
		)
	}

	if len(faktTradeMethods) == 0 {
		return nil, human_error.NotFound(
			fmt.Errorf("%s: no fakt trade methods found", op),
			"Не удалось найти методы закупок 'Увеличение суммы договора'",
		)
	}

	return &pb_contract_diff.GetContractDiffFaktTradeMethodsResponse{
		FaktTradeMethods: faktTradeMethods,
	}, nil
}
