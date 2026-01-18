package contract_fragmentation

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_fragmentation/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetContractFragmentations(
	ctx context.Context,
	req *pb.GetContractFragmentationsRequest,
) (*pb.GetContractFragmentationsResponse, error) {
	const op = "GetContractFragmentations"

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
			TruCode:         req.GetTruCode(),
		},
		pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
		i.svc.GetContractFragmentations,
		new(analysis.ContractFragmentation).ToProtoSlice,
		func(pbItems []*pb.ContractFragmentation, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetContractFragmentationsResponse{
				ContractFragmentations: pbItems,
				Page:                   page,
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
	return response, nil
}
