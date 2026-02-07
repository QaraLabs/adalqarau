package anomalous_prices

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/anomalous_prices/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateAnomalousPrice(
	ctx context.Context,
	req *connect.Request[pb.UpdateAnomalousPriceRequest],
) (*connect.Response[pb.UpdateAnomalousPriceResponse], error) {
	const op = "UpdateAnomalousPrice"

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
			Reason:     req.Msg.Reason,     //nolint:protogetter // Reason is *string
			AssignedTo: req.Msg.AssignedTo, //nolint:protogetter // AssignedTo is *string
		},
		export.IndicatorAnomalousPrices,
		i.svc.UpdateAnomalousPrice,
		func() *pb.UpdateAnomalousPriceResponse {
			return &pb.UpdateAnomalousPriceResponse{}
		},
		"Не удалось обновить 'Аномальные цены'",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
