package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/internal/model/contract"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetContractDiffsByRootContractIds(
	ctx context.Context,
	req *pb.GetContractDiffsByRootContractIdsRequest,
) (*pb.GetContractDiffsByRootContractIdsResponse, error) {
	const op = "GetContractDiffsByRootContractIds"

	if len(req.GetRootContractIds()) == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			nil,
			"Пустой список root_contract_ids",
			human_error.BadRequest,
		)
	}

	var responseItems []*pb.ContractDiffsByRootContractIdResponse

	for _, rootContractID := range req.GetRootContractIds() {
		if responseItem := i.processRootContractID(ctx, rootContractID, op); responseItem != nil {
			responseItems = append(responseItems, responseItem)
		}
	}

	if len(responseItems) == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			nil,
			"Не удалось найти договоры по указанным идентификаторам основных договоров",
			human_error.NotFound,
		)
	}

	return &pb.GetContractDiffsByRootContractIdsResponse{
		Contracts: responseItems,
	}, nil
}

func (i *Implementation) processRootContractID(
	ctx context.Context,
	rootContractID int64,
	op string,
) *pb.ContractDiffsByRootContractIdResponse {
	if rootContractID <= 0 {
		logger.Errorf(ctx, "%s: Invalid root_contract_id: %d", op, rootContractID)
		return nil
	}

	contractDiff, contracts, err := i.svc.GetContractDiffsByRootContractID(ctx, rootContractID)
	if err != nil {
		logger.Errorf(
			ctx,
			"%s: Failed to fetch contract diffs for root_contract_id: %d",
			op,
			rootContractID,
		)
		return nil
	}

	if contractDiff == nil {
		logger.Warnf(ctx, "%s: No contract diff found for root_contract_id: %d", op, rootContractID)
		return nil
	}

	return &pb.ContractDiffsByRootContractIdResponse{
		RootContractId: rootContractID,
		ContractDiffs:  []*pb.ContractDiff{contractDiff.ToProto()},
		Contracts:      new(contract.Contract).ToContractsProto(contracts),
	}
}
