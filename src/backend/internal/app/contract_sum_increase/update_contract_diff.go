package contract_sum_increase

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateContractSumIncrease(
	ctx context.Context,
	req *connect.Request[pb.UpdateContractSumIncreaseRequest],
) (*connect.Response[pb.UpdateContractSumIncreaseResponse], error) {
	const op = "UpdateContractDiff"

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
		export.IndicatorContractDiff,
		i.svc.UpdateContractDiff,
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
