package minimal_dumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) UpdateMinimalDumping(
	ctx context.Context,
	req *connect.Request[pb.UpdateMinimalDumpingRequest],
) (*connect.Response[pb.UpdateMinimalDumpingResponse], error) {
	const op = "minimal_dumping.Implementation.UpdateMinimalDumping"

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

	result, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		updateRequest,
		export.IndicatorMinimalDumpingContracts,
		impl.svc.UpdateMinimalDumpingContract,
		func() *pb.UpdateMinimalDumpingResponse {
			return &pb.UpdateMinimalDumpingResponse{}
		},
		"Не удалось обновить 'Сверх низкие демпинговые договора'",
	)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(result), nil
}
