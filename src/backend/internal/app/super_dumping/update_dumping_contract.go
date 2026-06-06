package super_dumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) UpdateSuperDumping(
	ctx context.Context,
	req *connect.Request[pb.UpdateSuperDumpingRequest],
) (*connect.Response[pb.UpdateSuperDumpingResponse], error) {
	const op = "super_dumping.Implementation.UpdateSuperDumping"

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
		export.IndicatorDumpingContracts,
		impl.svc.UpdateDumpingContract,
		func() *pb.UpdateSuperDumpingResponse {
			return &pb.UpdateSuperDumpingResponse{}
		},
		"Не удалось обновить 'Сверх демпинговый договор'",
	)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(result), nil
}
