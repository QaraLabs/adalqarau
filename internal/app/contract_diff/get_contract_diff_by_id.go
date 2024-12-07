package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetContractDiffByID(ctx context.Context, req *pb.GetContractDiffByIDRequest) (*pb.GetContractDiffResponse, error) {
	diff, err := s.svc.GetContractDiffByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get contract diff")
	}

	return &pb.GetContractDiffResponse{
		ContractDiff: repack(diff),
	}, nil
}
