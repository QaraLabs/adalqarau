package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetContractDiffsByRootContractIds(
	ctx context.Context,
	req *pb.GetContractDiffsByRootContractIdsRequest,
) (*pb.GetContractDiffsByRootContractIdsResponse, error) {
	if len(req.GetRootContractIds()) == 0 {
		log.Error().Msg("Empty root_contract_ids")
		return nil, status.Errorf(codes.InvalidArgument, "root_contract_ids cannot be empty")
	}

	var responseItems []*pb.ContractDiffsByRootContractIdResponse

	for _, rootContractID := range req.GetRootContractIds() {
		if rootContractID <= 0 {
			log.Error().Msgf("Invalid root_contract_id: %d", rootContractID)
			continue
		}

		contractDiff, contracts, err := i.svc.GetContractDiffsByRootContractID(ctx, rootContractID)
		if err != nil {
			log.Error().
				Err(err).
				Msgf("Failed to fetch contract diffs for root_contract_id: %d", rootContractID)
			continue
		}

		if contractDiff == nil {
			log.Warn().Msgf("No contract diff found for root_contract_id: %d", rootContractID)
			continue
		}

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

		var contractSumDiffPercent, faktSumDiffPercent float64
		if contractDiff.ContractSumDiffPercent != nil {
			contractSumDiffPercent = *contractDiff.ContractSumDiffPercent
		}
		if contractDiff.FaktSumDiffPercent != nil {
			faktSumDiffPercent = *contractDiff.FaktSumDiffPercent
		}
		pbContractDiff := &pb.ContractDiff{
			Id:                     contractDiff.ID,
			LastId:                 contractDiff.LastID,
			FirstId:                contractDiff.FirstID,
			ContractSumDiffPercent: contractSumDiffPercent,
			FaktSumDiffPercent:     faktSumDiffPercent,
			CustomerBin:            contractDiff.CustomerBIN,
			SupplierBin:            contractDiff.SupplierBIN,
			Customer: &pb_shared.Customer{
				Pid:      contractDiff.Customer.PID,
				Bin:      contractDiff.Customer.BIN,
				Name:     contractDiff.Customer.NameRu,
				FullName: contractDiff.Customer.FullNameRu,
			},
			Supplier: &pb_shared.Supplier{
				Pid:      contractDiff.Supplier.PID,
				Bin:      contractDiff.Supplier.BIN,
				Name:     contractDiff.Supplier.NameRu,
				FullName: contractDiff.Supplier.FullNameRu,
			},
			ContractCount: int32(contractDiff.ContractCount),
			RegionId:      contractDiff.RegionID,
		}

		responseItems = append(responseItems, &pb.ContractDiffsByRootContractIdResponse{
			RootContractId: rootContractID,
			ContractDiffs:  []*pb.ContractDiff{pbContractDiff},
			Contracts:      pbContracts,
		})
	}

	if len(responseItems) == 0 {
		return nil, status.Errorf(
			codes.NotFound,
			"No contract diffs found for the provided root_contract_ids",
		)
	}

	return &pb.GetContractDiffsByRootContractIdsResponse{
		Contracts: responseItems,
	}, nil
}
