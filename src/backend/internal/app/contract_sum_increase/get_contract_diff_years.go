package contract_sum_increase

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetContractSumIncreaseYears(
	ctx context.Context,
	_ *connect.Request[pb.GetContractSumIncreaseYearsRequest],
) (*connect.Response[pb.GetContractSumIncreaseYearsResponse], error) {
	const op = "contract_sum_increase.Implementation.GetContractSumIncreaseYears"

	resp, err := handlers.HandleYearsRequest(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		func(years []int32) *pb.GetContractSumIncreaseYearsResponse {
			return &pb.GetContractSumIncreaseYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
