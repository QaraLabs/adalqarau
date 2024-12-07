package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Implementation) GetContractDiffsBySupplier(ctx context.Context, req *pb.GetContractDiffsBySupplierRequest) (*pb.GetContractDiffsResponse, error) {
	diffs, err := s.svc.GetContractDiffsBySupplier(ctx, req.SupplierBin)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get contract diffs")
	}

	var pbContractDiffs []*pb.ContractDiff
	for _, diff := range diffs {
		pbDiff := repack(diff)
		pbContractDiffs = append(pbContractDiffs, pbDiff)
	}

	return &pb.GetContractDiffsResponse{
		ContractDiffs: pbContractDiffs,
	}, nil
}
