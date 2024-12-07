package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) DeleteContractDiff(ctx context.Context, req *pb.DeleteContractDiffRequest) (*pb.DeleteContractDiffResponse, error) {
	if err := s.svc.DeleteContractDiff(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to delete contract diff")
	}

	return &pb.DeleteContractDiffResponse{
		Message: "Contract diff deleted successfully",
	}, nil
}
