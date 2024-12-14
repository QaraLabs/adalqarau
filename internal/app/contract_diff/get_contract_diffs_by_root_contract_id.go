package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetContractDiffsByRootContractId(ctx context.Context, req *pb.GetContractDiffsByRootContractIdRequest) (*pb.GetContractDiffsByRootContractIdResponse, error) {
	if req.RootContractId <= 0 {
		log.Error("Invalid root_contract_id")
		return nil, status.Errorf(codes.InvalidArgument, "Invalid root_contract_id")
	}

	contractDiff, contracts, err := s.svc.GetContractDiffsByRootContractId(ctx, req.RootContractId)
	if err != nil {
		log.WithError(err).Errorf("Failed to fetch contract diffs for root_contract_id: %d", req.RootContractId)
		return nil, status.Errorf(codes.Internal, "Failed to fetch contract diffs for root_contract_id")
	}

	if contractDiff == nil {
		return nil, status.Errorf(codes.NotFound, "No contract diff found for root_contract_id: %d", req.RootContractId)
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

	pbContractDiff := &pb.ContractDiff{
		Id:                         contractDiff.ID,
		LastId:                     contractDiff.LastID,
		FirstId:                    contractDiff.FirstID,
		ContractSumDiffPercent:     *contractDiff.ContractSumDiffPercent,
		ContractSumWndsDiffPercent: *contractDiff.ContractSumWndsDiffPercent,
		FaktSumDiffPercent:         *contractDiff.FaktSumDiffPercent,
		FaktSumWndsDiffPercent:     *contractDiff.FaktSumWndsDiffPercent,
		CalculatedAt:               contractDiff.CalculatedAt,
		CustomerBin:                contractDiff.CustomerBIN,
		SupplierBin:                contractDiff.SupplierBIN,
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
	}

	return &pb.GetContractDiffsByRootContractIdResponse{
		ContractDiff: pbContractDiff,
		Contracts:    pbContracts,
	}, nil
}
