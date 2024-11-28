package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetProblematicContractsByCustomer(ctx context.Context, req *pb.GetProblematicContractsByCustomerRequest) (*pb.GetProblematicContractsResponse, error) {
	contracts, err := s.svc.FetchProblematicContractsByCustomer(ctx, req.CustomerBin)
	if err != nil {
		log.WithError(err).Error("Failed to fetch problematic contracts by customer")
		return nil, status.Errorf(codes.Internal, "Failed to fetch problematic contracts by customer")
	}

	var pbContracts []*pb.ProblematicContract
	for _, contract := range contracts {
		pbContract := &pb.ProblematicContract{
			Id:                contract.ID,
			ContractNumberSys: contract.ContractNumberSys,
			Crdate:            contract.CrDate,
			PayDate:           contract.PayDate,
			ActTypes:          contract.ActTypes,
			PaySum:            contract.PaySum,
		}
		pbContracts = append(pbContracts, pbContract)
	}

	return &pb.GetProblematicContractsResponse{
		Contracts: pbContracts,
	}, nil
}
