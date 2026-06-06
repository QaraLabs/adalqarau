package contract_sum_increase

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) UpdateContractSumIncrease(
	ctx context.Context,
	req *connect.Request[pb.UpdateContractSumIncreaseRequest],
) (*connect.Response[pb.UpdateContractSumIncreaseResponse], error) {
	const op = "contract_sum_increase.Implementation.UpdateContractSumIncrease"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}

	reason := req.Msg.GetReason()
	assignedTo := req.Msg.GetAssignedTo()
	updateRequest := handlers.ContractUpdateRequest{
		ID:     req.Msg.GetId(),
		Status: int32(req.Msg.GetStatus()),
	}
	if req.Msg.Reason != nil {
		updateRequest.Reason = &reason
	}
	if req.Msg.AssignedTo != nil {
		updateRequest.AssignedTo = &assignedTo
	}

	resp, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		updateRequest,
		export.IndicatorContractDiff,
		impl.svc.UpdateContractDiff,
		func() *pb.UpdateContractSumIncreaseResponse {
			return &pb.UpdateContractSumIncreaseResponse{}
		},
		"Не удалось обновить 'Увеличение суммы договора'",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
