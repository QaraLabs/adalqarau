package super_dumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateSuperDumping(
	ctx context.Context,
	req *connect.Request[pb.UpdateSuperDumpingRequest],
) (*connect.Response[pb.UpdateSuperDumpingResponse], error) {
	const op = "UpdateDumpingContract"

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
		export.IndicatorDumpingContracts,
		i.svc.UpdateDumpingContract,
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
