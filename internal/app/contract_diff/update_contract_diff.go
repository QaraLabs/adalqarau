package contract_diff

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Implementation) UpdateContractDiff(
	ctx context.Context,
	req *pb.UpdateContractDiffRequest,
) (*emptypb.Empty, error) {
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
	if err = s.svc.UpdateContractDiff(ctx, updateRequest); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update contract diff: %v", err)
	}

	return &emptypb.Empty{}, nil
}
