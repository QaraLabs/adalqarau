package contract_fragmentation

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_fragmentation/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateContractFragmentation(
	ctx context.Context,
	req *connect.Request[pb.UpdateContractFragmentationRequest],
) (*connect.Response[pb.UpdateContractFragmentationResponse], error) {
	const op = "UpdateContractFragmentation"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}

	resp, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:         req.Msg.GetId(),
			Status:     int32(req.Msg.GetStatus()),
			Reason:     handlers.GetOptionalStringField(req.Msg, "reason"),
			AssignedTo: handlers.GetOptionalStringField(req.Msg, "assigned_to"),
		},
		export.IndicatorContractFragmentation,
		i.svc.UpdateContractFragmentation,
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
