package contract_fragmentation

import (
	"context"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/analysis"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/contract_fragmentation/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetContractFragmentations(
	ctx context.Context,
	req *connect.Request[pb.GetContractFragmentationsRequest],
) (*connect.Response[pb.GetContractFragmentationsResponse], error) {
	const op = "GetContractFragmentations"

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
			FaktTradeMethod: req.Msg.GetFaktTradeMethod(),
			Status:          int32(req.Msg.GetStatus()),
			TruCode:         req.Msg.GetTruCode(),
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		i.svc.GetContractFragmentations,
		new(analysis.ContractFragmentation).ToProtoSlice,
		func(pbItems []*pb.ContractFragmentation, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetContractFragmentationsResponse{
				ContractFragmentations: pbItems,
				Page:                   page,
				LastUpdated: handlers.ResolveLastUpdated(
					ctx,
					i.svc.GetLastUpdatedAt,
					op,
				),
			}
		},
		"Нет доступных 'Фрагментация договора'",
	)
	if err != nil {
		return nil, err
	}

	response, ok := result.(*pb.GetContractFragmentationsResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return connect.NewResponse(response), nil
}
