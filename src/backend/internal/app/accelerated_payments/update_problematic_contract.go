package accelerated_payments

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/accelerated_payments/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateAcceleratedPayment(
	ctx context.Context,
	req *connect.Request[pb.UpdateAcceleratedPaymentRequest],
) (*connect.Response[pb.UpdateAcceleratedPaymentResponse], error) {
	const op = "UpdateProblematicContract"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, errors.New("доступ запрещён: роль 'viewer' разрешает только чтение")
	}

	resp, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:         req.Msg.GetId(),
			Status:     int32(req.Msg.GetStatus()),
			Reason:     req.Msg.Reason,     //nolint:protogetter // optional field, nil is valid
			AssignedTo: req.Msg.AssignedTo, //nolint:protogetter // optional field, nil is valid
		},
		export.IndicatorProblematicContracts,
		i.svc.UpdateProblematicContract,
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
