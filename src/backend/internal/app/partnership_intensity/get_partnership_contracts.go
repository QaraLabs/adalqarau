package partnershipintensity

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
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
	page, limit := contractPage(req.Msg.GetPagination())
	items, total, err := impl.svc.GetPartnershipContracts(
		ctx,
		req.Msg.GetCustomerBin(),
		req.Msg.GetSupplierBin(),
		year,
		info.Regions.ToInt32s(),
		limit,
		(page-1)*limit,
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить договоры",
			human_error.Internal,
		)
	}
	filter := export.GetIndicatorFilter{Page: page, Limit: limit}
	return connect.NewResponse(&pb.GetPartnershipContractsResponse{
		Contracts: new(contract.Contract).ToContractsProto(items),
		Page:      handlers.BuildPageDescriptor(int(total), &filter),
	}), nil
}

func contractPage(pagination *pbshared.PaginationRequest) (int32, int32) {
	page := int32(filters.DefaultPage)
	limit := int32(filters.DefaultLimit)
	if pagination != nil {
		if pagination.GetPage() > 0 {
			page = pagination.GetPage()
		}
		if pagination.GetLimit() >= filters.MinLimit && pagination.GetLimit() <= filters.MaxLimit {
			limit = pagination.GetLimit()
		}
	}
	return page, limit
}
