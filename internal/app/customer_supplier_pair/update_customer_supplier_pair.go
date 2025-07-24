package customer_supplier_pair

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) UpdateCustomerSupplierPair(
	ctx context.Context,
	req *pb.UpdateCustomerSupplierPairRequest,
) (*pb.UpdateCustomerSupplierPairResponse, error) {
	const op = "UpdateCustomerSupplierPair"

	ctxInfo, err := contextinfo.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о контексте запроса",
			human_error.Internal,
		)
	}
	login := ctxInfo.Username
	updateRequest := models.GetUpdateRequest(
		models.IndicatorCustomerSupplierPairs,
		req.GetId(),
		int(req.GetStatus()),
		login,
		time.Now(),
		req.GetReason(),
	)
	if err = i.svc.UpdateCustomerSupplierPair(ctx, updateRequest); err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось обновить пару 'Заказчик - Поставщик'",
			human_error.Internal,
		)
	}

	return &pb.UpdateCustomerSupplierPairResponse{}, nil
}
