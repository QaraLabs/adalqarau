package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/rs/zerolog/log"
)

func (i *Implementation) convertContractsToPb(contracts []models.Contract) []*pb_shared.Contract {
	var pbContracts []*pb_shared.Contract
	for _, contract := range contracts {
		pbContracts = append(pbContracts, &pb_shared.Contract{
			Id:             contract.ID,
			ContractSum:    contract.ContractSum,
			FaktSum:        contract.FaktSum,
			RootId:         contract.RootID,
			ParentId:       contract.ParentID,
			CustomerBin:    contract.CustomerBIN,
			SupplierBin:    contract.SupplierBIN,
			Crdate:         contract.CrDate,
			LastUpdateDate: contract.LastUpdateDate,
			FinYear:        int32(contract.FinYear),
		})
	}
	return pbContracts
}

func (i *Implementation) convertContractDiffToPb(
	contractDiff *models.ContractDiff,
) *pb.ContractDiff {
	return contractDiff.ToProto()
}

func (i *Implementation) processRootContractID(
	ctx context.Context,
	rootContractID int64,
	op string,
) *pb.ContractDiffsByRootContractIdResponse {
	if rootContractID <= 0 {
		log.Error().Msgf("%s: Invalid root_contract_id: %d", op, rootContractID)
		return nil
	}

	contractDiff, contracts, err := i.svc.GetContractDiffsByRootContractID(ctx, rootContractID)
	if err != nil {
		log.Error().
			Err(err).
			Msgf("%s: Failed to fetch contract diffs for root_contract_id: %d", op, rootContractID)
		return nil
	}

	if contractDiff == nil {
		log.Warn().
			Msgf("%s: No contract diff found for root_contract_id: %d", op, rootContractID)
		return nil
	}

	pbContracts := i.convertContractsToPb(contracts)
	pbContractDiff := i.convertContractDiffToPb(contractDiff)

	return &pb.ContractDiffsByRootContractIdResponse{
		RootContractId: rootContractID,
		ContractDiffs:  []*pb.ContractDiff{pbContractDiff},
		Contracts:      pbContracts,
	}
}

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
