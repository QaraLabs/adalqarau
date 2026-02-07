package partnership_intensity

import (
	"context"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/analysis"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/partnership_intensity/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetPartnershipIntensities(
	ctx context.Context,
	req *connect.Request[pb.GetPartnershipIntensitiesRequest],
) (*connect.Response[pb.GetPartnershipIntensitiesResponse], error) {
	const op = "GetCustomerSupplierPairs"

	result, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			// Legacy fields for backward compatibility
			Page:  req.Msg.GetPage(),  //nolint:staticcheck // legacy field
			Limit: req.Msg.GetLimit(), //nolint:staticcheck // legacy field
			// New structured pagination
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
		func(pbPairs []*pb.PartnershipIntensity, page *pbshared.PageDescriptor) interface{} {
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

	response, ok := result.(*pb.GetPartnershipIntensitiesResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return connect.NewResponse(response), nil
}
