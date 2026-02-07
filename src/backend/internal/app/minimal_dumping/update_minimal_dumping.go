package minimal_dumping

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/minimal_dumping/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateMinimalDumping(
	ctx context.Context,
	req *connect.Request[pb.UpdateMinimalDumpingRequest],
) (*connect.Response[pb.UpdateMinimalDumpingResponse], error) {
	const op = "UpdateMinimalDumping"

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
			Reason:     req.Msg.Reason,     //nolint:protogetter // optional field, nil is valid
			AssignedTo: req.Msg.AssignedTo, //nolint:protogetter // optional field, nil is valid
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
