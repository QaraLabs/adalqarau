package customer_supplier_pair

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/export"

	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateCustomerSupplierPair(
	ctx context.Context,
	req *pb.UpdateCustomerSupplierPairRequest,
) (*pb.UpdateCustomerSupplierPairResponse, error) {
	const op = "UpdateCustomerSupplierPair"

	reason := req.GetReason()
	result, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:     req.GetId(),
			Status: int32(req.GetStatus()),
			Reason: &reason,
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
