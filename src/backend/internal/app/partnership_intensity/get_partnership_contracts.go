package partnershipintensity

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetPartnershipContracts(
	ctx context.Context,
	req *connect.Request[pb.GetPartnershipContractsRequest],
) (*connect.Response[pb.GetPartnershipContractsResponse], error) {
	const op = "partnership_intensity.Implementation.GetPartnershipContracts"

	if req.Msg.GetCustomerBin() == "" || req.Msg.GetSupplierBin() == "" {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			nil,
			"Не указаны БИН заказчика и поставщика",
			human_error.BadRequest,
		)
	}
	info, err := handlers.GetContextInfoSafely(ctx, op)
	if err != nil {
		return nil, err
	}
	year, err := handlers.ResolveHistoricalYear(ctx, req.Msg.GetYear())
	if err != nil {
		return nil, err
	}
	pagination, err := filters.NormalizePagination(
		req.Msg.GetPagination().GetPage(),
		req.Msg.GetPagination().GetLimit(),
	)
	if err != nil {
		return nil, human_error.BadRequest(err, "Некорректные параметры пагинации")
	}
	items, total, err := impl.svc.GetPartnershipContracts(
		ctx,
		req.Msg.GetCustomerBin(),
		req.Msg.GetSupplierBin(),
		year,
		info.Regions.ToInt32s(),
		pagination.Limit,
		pagination.Offset,
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить договоры",
			human_error.Internal,
		)
	}
	filter := export.GetIndicatorFilter{Page: pagination.Page, Limit: pagination.Limit}
	return connect.NewResponse(&pb.GetPartnershipContractsResponse{
		Contracts: protomapping.ContractsToProto(items),
		Page:      handlers.BuildPageDescriptor(int(total), &filter),
	}), nil
}
