package minimal_dumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateMinimalDumping(
	ctx context.Context,
	req *connect.Request[pb.UpdateMinimalDumpingRequest],
) (*connect.Response[pb.UpdateMinimalDumpingResponse], error) {
	const op = "UpdateMinimalDumping"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}

	result, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:         req.Msg.GetId(),
			Status:     int32(req.Msg.GetStatus()),
			Reason:     handlers.GetOptionalStringField(req.Msg, "reason"),
			AssignedTo: handlers.GetOptionalStringField(req.Msg, "assigned_to"),
		},
		export.IndicatorMinimalDumpingContracts,
		i.svc.UpdateMinimalDumpingContract,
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
