package dumping_contracts

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/api/dumping_contract"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Implementation) UpdateDumpingContract(
	ctx context.Context,
	req *pb.UpdateDumpingContractRequest,
) (*emptypb.Empty, error) {
	ctxInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get context info: %v", err)
	}
	login := ctxInfo.Username
	updateRequest := models.GetUpdateRequest(
		models.IndicatorDumpingContracts,
		req.GetId(),
		int(req.GetStatus()),
		login,
		time.Now(),
		req.GetReason(),
	)
	if err = s.svc.UpdateDumpingContract(ctx, updateRequest); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update dumping contract: %v", err)
	}

	return &emptypb.Empty{}, nil
}
