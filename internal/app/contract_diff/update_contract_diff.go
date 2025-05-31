package contract_diff

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) UpdateContractDiff(
	ctx context.Context,
	req *pb.UpdateContractDiffRequest,
) (*pb.UpdateContractDiffResponse, error) {
	ctxInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get context info: %v", err)
	}
	login := ctxInfo.Username
	updateRequest := models.GetUpdateRequest(
		models.IndicatorContractDiff,
		req.GetId(),
		int(req.GetStatus()),
		login,
		time.Now(),
		req.GetReason(),
	)
	if err = i.svc.UpdateContractDiff(ctx, updateRequest); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update contract diff: %v", err)
	}

	return &pb.UpdateContractDiffResponse{}, nil
}
