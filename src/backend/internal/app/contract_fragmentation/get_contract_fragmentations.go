package contract_fragmentation

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_fragmentation/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (i *Implementation) GetContractFragmentations(
	ctx context.Context,
	req *connect.Request[pb.GetContractFragmentationsRequest],
) (*connect.Response[pb.GetContractFragmentationsResponse], error) {
	const op = "GetContractFragmentations"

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
			FaktTradeMethod: req.Msg.GetFaktTradeMethod(),
			Status:          int32(req.Msg.GetStatus()),
			TruCode:         req.Msg.GetTruCode(),
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		i.svc.GetContractFragmentations,
		new(analysis.ContractFragmentation).ToProtoSlice,
		func(pbItems []*pb.ContractFragmentation, page *pbshared.PageDescriptor) *pb.GetContractFragmentationsResponse {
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

	return connect.NewResponse(response), nil
}
