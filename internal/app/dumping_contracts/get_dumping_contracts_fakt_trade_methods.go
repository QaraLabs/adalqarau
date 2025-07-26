package dumping_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetDumpingContractsFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetDumpingContractsFaktTradeMethodsRequest,
) (*pb.GetDumpingContractsFaktTradeMethodsResponse, error) {
	const op = "GetDumpingContractsFaktTradeMethods"

	faktTradeMethods, err := i.svc.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить доступные методы закупки для 'Сверх демпинговых договоров'",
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

	return &pb.GetDumpingContractsFaktTradeMethodsResponse{
		FaktTradeMethods: faktTradeMethods,
	}, nil
}
