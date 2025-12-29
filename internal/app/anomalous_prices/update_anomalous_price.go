package anomalous_prices

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/export"
	pb "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
	"github.com/DACA-Project/daca-api/internal/tools/context_info"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateAnomalousPrice(
	ctx context.Context,
	req *pb.UpdateAnomalousPriceRequest,
) (*pb.UpdateAnomalousPriceResponse, error) {
	const op = "UpdateAnomalousPrice"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, errors.New("доступ запрещён: роль 'viewer' разрешает только чтение")
	}

	return handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:         req.GetId(),
			Status:     int32(req.GetStatus()),
			Reason:     req.Reason,     //nolint:protogetter // Reason is *string
			AssignedTo: req.AssignedTo, //nolint:protogetter // AssignedTo is *string
		},
		export.IndicatorAnomalousPrices,
		i.svc.UpdateAnomalousPrice,
		func() *pb.UpdateAnomalousPriceResponse {
			return &pb.UpdateAnomalousPriceResponse{}
		},
		"Не удалось обновить 'Аномальные цены'",
	)
}
