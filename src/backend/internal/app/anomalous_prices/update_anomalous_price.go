package anomalous_prices

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/anomalous_prices/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateAnomalousPrice(
	ctx context.Context,
	req *connect.Request[pb.UpdateAnomalousPriceRequest],
) (*connect.Response[pb.UpdateAnomalousPriceResponse], error) {
	const op = "UpdateAnomalousPrice"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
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
