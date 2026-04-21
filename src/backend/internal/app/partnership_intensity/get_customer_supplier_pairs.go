package partnership_intensity

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (i *Implementation) GetPartnershipIntensities(
	ctx context.Context,
	req *connect.Request[pb.GetPartnershipIntensitiesRequest],
) (*connect.Response[pb.GetPartnershipIntensitiesResponse], error) {
	const op = "GetCustomerSupplierPairs"

	response, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			Page:            handlers.GetLegacyPage(req.Msg),
			Limit:           handlers.GetLegacyLimit(req.Msg),
			Pagination:      req.Msg.GetPagination(),
			SortCriteria:    req.Msg.GetSortCriteria(),
			SearchText:      req.Msg.GetSearchText(),
			Year:            req.Msg.GetYear(),
			FaktTradeMethod: "",
			Status:          int32(req.Msg.GetStatus()),
		},
		pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
		i.svc.GetCustomerSupplierPairs,
		new(analysis.CustomerSupplierPair).ToProtoSlice,
		func(pbPairs []*pb.PartnershipIntensity, page *pbshared.PageDescriptor) *pb.GetPartnershipIntensitiesResponse {
			return &pb.GetPartnershipIntensitiesResponse{
				Pairs:       pbPairs,
				Page:        page,
				LastUpdated: handlers.ResolveLastUpdated(ctx, i.svc.GetLastUpdatedAt, op),
			}
		},
		"Нет пар 'Заказчик - Поставщик' для указанных параметров",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(response), nil
}
