package customer_supplier_pair

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/context_info"

	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateCustomerSupplierPair(
	ctx context.Context,
	req *pb.UpdateCustomerSupplierPairRequest,
) (*pb.UpdateCustomerSupplierPairResponse, error) {
	const op = "UpdateCustomerSupplierPair"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, errors.New("доступ запрещён: роль 'viewer' разрешает только чтение")
	}

	reason := req.GetReason()
	assignedTo := req.GetAssignedTo()
	result, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:         req.GetId(),
			Status:     int32(req.GetStatus()),
			Reason:     &reason,
			AssignedTo: &assignedTo,
		},
		export.IndicatorCustomerSupplierPairs,
		i.svc.UpdateCustomerSupplierPair,
		func() *pb.UpdateCustomerSupplierPairResponse {
			return &pb.UpdateCustomerSupplierPairResponse{}
		},
		"Не удалось обновить пару 'Заказчик - Поставщик'",
	)
	if err != nil {
		return nil, err
	}

	return result, nil
}
