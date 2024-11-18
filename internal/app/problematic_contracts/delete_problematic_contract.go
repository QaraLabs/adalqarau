package problematic_contracts

import (
	"context"

	pb "github.com/RomanVassilchenko/DACA/internal/api/problematic_contract"
)

func (s *Implementation) DeleteProblematicContract(ctx context.Context, req *pb.DeleteProblematicContractRequest) (*pb.DeleteProblematicContractResponse, error) {
	err := s.svc.DeleteProblematicContract(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.DeleteProblematicContractResponse{Message: "ok"}, nil
}
