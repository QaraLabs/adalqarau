package contract_sum_increase

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_sum_increase/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetContractSumIncreases(
	ctx context.Context,
	req *pb.GetContractSumIncreasesRequest,
) (*pb.GetContractSumIncreasesResponse, error) {
	const op = "GetContractDiffs"

	result, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			// Legacy fields for backward compatibility
			Page:  req.GetPage(),  //nolint:staticcheck // legacy field
			Limit: req.GetLimit(), //nolint:staticcheck // legacy field
			// New structured pagination
			Pagination:      req.GetPagination(),
			SortCriteria:    req.GetSortCriteria(),
			SearchText:      req.GetSearchText(),
			Year:            req.GetYear(),
			FaktTradeMethod: req.GetFaktTradeMethod(),
			Status:          int32(req.GetStatus()),
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		i.svc.GetContractDiffs,
		new(analysis.ContractDiff).ToProtoSlice,
		func(pbContractDiffs []*pb.ContractSumIncrease, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetContractSumIncreasesResponse{
				ContractSumIncreases: pbContractDiffs,
				Page:                 page,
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
	return response, nil
}
