package contract_fragmentation

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_fragmentation/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) UpdateContractFragmentation(
	ctx context.Context,
	req *connect.Request[pb.UpdateContractFragmentationRequest],
) (*connect.Response[pb.UpdateContractFragmentationResponse], error) {
	const op = "contract_fragmentation.Implementation.UpdateContractFragmentation"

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
		export.IndicatorContractFragmentation,
		impl.svc.UpdateContractFragmentation,
		func() *pb.UpdateContractFragmentationResponse {
			return &pb.UpdateContractFragmentationResponse{}
		},
		"Не удалось обновить 'Фрагментация договора'",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
