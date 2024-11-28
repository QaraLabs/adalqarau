package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetProblematicContractByID(ctx context.Context, req *pb.GetProblematicContractByIDRequest) (*pb.GetProblematicContractResponse, error) {
	contract, err := s.svc.FetchProblematicContractByID(ctx, req.Id)
	if err != nil {
		log.WithError(err).Error("Failed to fetch problematic contract by ID")
		return nil, status.Errorf(codes.Internal, "Failed to fetch problematic contract by ID")
	}

	return &pb.GetProblematicContractResponse{
		Contract: &pb.ProblematicContract{
			Id:                contract.ID,
			ContractNumberSys: contract.ContractNumberSys,
			Crdate:            contract.CrDate,
			PayDate:           contract.PayDate,
			ActTypes:          contract.ActTypes,
			PaySum:            contract.PaySum,
		},
	}, nil
}
