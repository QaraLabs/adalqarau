package problematic_contracts

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) UpdateProblematicContract(
	ctx context.Context,
	req *pb.UpdateProblematicContractRequest,
) (*pb.UpdateProblematicContractResponse, error) {
	ctxInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get context info: %v", err)
	}
	login := ctxInfo.Username
	updateRequest := models.GetUpdateRequest(
		models.IndicatorProblematicContracts,
		req.GetId(),
		int(req.GetStatus()),
		login,
		time.Now(),
		req.GetReason(),
	)
	if err = i.svc.UpdateProblematicContract(ctx, updateRequest); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update problematic contract: %v", err)
	}

	return &pb.UpdateProblematicContractResponse{}, nil
}
