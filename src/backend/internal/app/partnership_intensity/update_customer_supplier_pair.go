package partnership_intensity

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) UpdatePartnershipIntensity(
	ctx context.Context,
	req *connect.Request[pb.UpdatePartnershipIntensityRequest],
) (*connect.Response[pb.UpdatePartnershipIntensityResponse], error) {
	const op = "partnership_intensity.Implementation.UpdatePartnershipIntensity"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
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
		impl.svc.UpdateCustomerSupplierPair,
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
