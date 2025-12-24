package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetContractDiffs(
	ctx context.Context,
	req *pb.GetContractDiffsRequest,
) (*pb.GetContractDiffsResponse, error) {
	const op = "GetContractDiffs"

	result, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			// Legacy fields for backward compatibility
			Page:  req.GetPage(),  //nolint:staticcheck // deprecated until 2025-09-15
			Limit: req.GetLimit(), //nolint:staticcheck // deprecated until 2025-09-15
			// New structured pagination
			Pagination:      req.GetPagination(),
			SortCriteria:    req.GetSortCriteria(),
			SearchText:      req.GetSearchText(),
			Year:            req.GetYear(),
			FaktTradeMethod: req.GetFaktTradeMethod(),
			Status:          int32(req.GetStatus()),
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
		i.svc.GetContractDiffs,
		new(analysis.ContractDiff).ToProtoSlice,
		func(pbContractDiffs []*pb.ContractDiff, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetContractDiffsResponse{
				ContractDiffs: pbContractDiffs,
				Page:          page,
			}
		},
		"Не удалось найти 'Увеличение суммы договора' по указанным критериям",
	)
	if err != nil {
		return nil, err
	}

	response, ok := result.(*pb.GetContractDiffsResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return response, nil
}
