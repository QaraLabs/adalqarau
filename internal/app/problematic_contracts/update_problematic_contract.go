package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	"github.com/DACA-Project/daca-api/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Implementation) UpdateProblematicContract(ctx context.Context, req *pb.UpdateProblematicContractRequest) (*emptypb.Empty, error) {
	updateRequest := models.GetUpdateRequest(req.Id, models.IndicatorStatus(req.Status), req.Reason)
	if err := s.svc.UpdateProblematicContract(ctx, updateRequest); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update problematic contract: %v", err)
	}

	return &emptypb.Empty{}, nil
}
