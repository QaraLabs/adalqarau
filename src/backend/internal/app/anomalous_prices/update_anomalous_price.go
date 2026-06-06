package anomalous_prices

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/anomalous_prices/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) UpdateAnomalousPrice(
	ctx context.Context,
	req *connect.Request[pb.UpdateAnomalousPriceRequest],
) (*connect.Response[pb.UpdateAnomalousPriceResponse], error) {
	const op = "anomalous_prices.Implementation.UpdateAnomalousPrice"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}

	reason := req.Msg.GetReason()
	assignedTo := req.Msg.GetAssignedTo()
	updateRequest := handlers.ContractUpdateRequest{
		ID:     req.Msg.GetId(),
		Status: int32(req.Msg.GetStatus()),
	}
	if req.Msg.Reason != nil {
		updateRequest.Reason = &reason
	}
	if req.Msg.AssignedTo != nil {
		updateRequest.AssignedTo = &assignedTo
	}

	resp, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		updateRequest,
		export.IndicatorAnomalousPrices,
		impl.svc.UpdateAnomalousPrice,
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
