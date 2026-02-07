package partnership_intensity

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/partnership_intensity/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdatePartnershipIntensity(
	ctx context.Context,
	req *connect.Request[pb.UpdatePartnershipIntensityRequest],
) (*connect.Response[pb.UpdatePartnershipIntensityResponse], error) {
	const op = "UpdateCustomerSupplierPair"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, errors.New("доступ запрещён: роль 'viewer' разрешает только чтение")
	}

	reason := req.Msg.GetReason()
	assignedTo := req.Msg.GetAssignedTo()
	result, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:         req.Msg.GetId(),
			Status:     int32(req.Msg.GetStatus()),
			Reason:     &reason,
			AssignedTo: &assignedTo,
		},
		export.IndicatorCustomerSupplierPairs,
		i.svc.UpdateCustomerSupplierPair,
		func() *pb.UpdatePartnershipIntensityResponse {
			return &pb.UpdatePartnershipIntensityResponse{}
		},
		"Не удалось обновить пару 'Заказчик - Поставщик'",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(result), nil
}
