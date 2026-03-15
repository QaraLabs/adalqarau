package contract_fragmentation

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/contract_fragmentation/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateContractFragmentation(
	ctx context.Context,
	req *connect.Request[pb.UpdateContractFragmentationRequest],
) (*connect.Response[pb.UpdateContractFragmentationResponse], error) {
	const op = "UpdateContractFragmentation"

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
