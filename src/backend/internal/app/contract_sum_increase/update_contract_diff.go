package contract_sum_increase

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/contract_sum_increase/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateContractSumIncrease(
	ctx context.Context,
	req *connect.Request[pb.UpdateContractSumIncreaseRequest],
) (*connect.Response[pb.UpdateContractSumIncreaseResponse], error) {
	const op = "UpdateContractDiff"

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
			Reason:     req.Msg.Reason,     //nolint:protogetter // Reason is *string, GetReason() returns string
			AssignedTo: req.Msg.AssignedTo, //nolint:protogetter // AssignedTo is *string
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
