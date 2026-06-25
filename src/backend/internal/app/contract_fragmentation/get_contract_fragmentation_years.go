package contractfragmentation

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_fragmentation/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetContractFragmentationYears(
	ctx context.Context,
	_ *connect.Request[pb.GetContractFragmentationYearsRequest],
) (*connect.Response[pb.GetContractFragmentationYearsResponse], error) {
	const op = "contract_fragmentation.Implementation.GetContractFragmentationYears"

	resp, err := handlers.HandleYearsRequestOrEmpty(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		func(years []int32) *pb.GetContractFragmentationYearsResponse {
			return &pb.GetContractFragmentationYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
