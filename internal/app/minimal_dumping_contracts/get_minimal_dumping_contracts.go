package minimal_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetMinimalDumpingContracts(
	ctx context.Context,
	req *pb.GetMinimalDumpingContractsRequest,
) (*pb.GetMinimalDumpingContractsResponse, error) {
	const op = "GetMinimalDumpingContracts"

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
		pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
		i.svc.GetMinimalDumpingContracts,
		new(analysis.MinimalDumpingContract).ToProtoSlice,
		func(pbContracts []*pb.MinimalDumpingContract, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetMinimalDumpingContractsResponse{
				Contracts: pbContracts,
				Page:      page,
			}
		},
		"Нет доступных 'Сверх низкие демпинговые договора'",
	)
	if err != nil {
		return nil, err
	}

	response, ok := result.(*pb.GetMinimalDumpingContractsResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return response, nil
}
