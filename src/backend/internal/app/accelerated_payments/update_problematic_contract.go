package accelerated_payments

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/accelerated_payments/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) UpdateAcceleratedPayment(
	ctx context.Context,
	req *connect.Request[pb.UpdateAcceleratedPaymentRequest],
) (*connect.Response[pb.UpdateAcceleratedPaymentResponse], error) {
	const op = "accelerated_payments.Implementation.UpdateAcceleratedPayment"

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
		export.IndicatorProblematicContracts,
		impl.svc.UpdateProblematicContract,
		func() *pb.UpdateAcceleratedPaymentResponse {
			return &pb.UpdateAcceleratedPaymentResponse{}
		},
		"Не удалось обновить 'Ускоренное согласование оплаты'",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
