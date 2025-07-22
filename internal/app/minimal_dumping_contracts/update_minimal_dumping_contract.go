package minimal_dumping_contracts

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
)

func (i *Implementation) UpdateMinimalDumpingContract(
	ctx context.Context,
	req *pb.UpdateMinimalDumpingContractRequest,
) (*pb.UpdateMinimalDumpingContractResponse, error) {
	updateReq := models.UpdateRequest{
		Indicator:   models.IndicatorMinimalDumpingContracts,
		IndicatorID: req.GetId(),
		Status:      models.IndicatorStatus(req.GetStatus()),
		Reason:      req.Reason,
	}

	err := i.svc.UpdateMinimalDumpingContract(ctx, updateReq)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"failed to update minimal dumping contract: %v",
			err,
		)
	}

	return &pb.UpdateMinimalDumpingContractResponse{}, nil
}
