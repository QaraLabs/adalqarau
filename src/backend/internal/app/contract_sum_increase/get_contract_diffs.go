package contract_sum_increase

import (
	"context"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/analysis"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/contract_sum_increase/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetContractSumIncreases(
	ctx context.Context,
	req *connect.Request[pb.GetContractSumIncreasesRequest],
) (*connect.Response[pb.GetContractSumIncreasesResponse], error) {
	const op = "GetContractDiffs"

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
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		i.svc.GetContractDiffs,
		new(analysis.ContractDiff).ToProtoSlice,
		func(pbContractDiffs []*pb.ContractSumIncrease, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetContractSumIncreasesResponse{
				ContractSumIncreases: pbContractDiffs,
				Page:                 page,
				LastUpdated:          handlers.ResolveLastUpdated(ctx, i.svc.GetLastUpdatedAt, op),
			}
		},
		"Не удалось найти 'Увеличение суммы договора' по указанным критериям",
	)
	if err != nil {
		return nil, err
	}

	response, ok := result.(*pb.GetContractSumIncreasesResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return connect.NewResponse(response), nil
}
