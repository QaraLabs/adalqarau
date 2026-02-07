package super_dumping

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/super_dumping/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateSuperDumping(
	ctx context.Context,
	req *connect.Request[pb.UpdateSuperDumpingRequest],
) (*connect.Response[pb.UpdateSuperDumpingResponse], error) {
	const op = "UpdateDumpingContract"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, errors.New("доступ запрещён: роль 'viewer' разрешает только чтение")
	}

	result, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:         req.Msg.GetId(),
			Status:     int32(req.Msg.GetStatus()),
			Reason:     req.Msg.Reason,     //nolint:protogetter // Reason is *string, GetReason() returns string
			AssignedTo: req.Msg.AssignedTo, //nolint:protogetter // AssignedTo is *string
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
