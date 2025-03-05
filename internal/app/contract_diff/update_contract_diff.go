package contract_diff

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	"github.com/DACA-Project/daca-api/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Implementation) UpdateContractDiff(ctx context.Context, req *pb.UpdateContractDiffRequest) (*emptypb.Empty, error) {
	updateRequest := models.GetUpdateRequest(req.Id, models.IndicatorStatus(req.Status), req.Reason)
	if err := s.svc.UpdateContractDiff(ctx, updateRequest); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update contract diff: %v", err)
	}

	return &emptypb.Empty{}, nil
}
