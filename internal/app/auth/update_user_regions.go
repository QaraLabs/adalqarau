package auth

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/region"
	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) UpdateUserRegions(
	ctx context.Context,
	req *pb.UpdateUserRegionsRequest,
) (*pb.UpdateUserRegionsResponse, error) {
	const op = "UpdateUserRegions"

	// Convert protobuf regions to model regions
	regions := region.FromProtoSlice(req.GetRegions())

	// Call the service layer to update user regions
	updatedRegions, err := i.svc.UpdateUserRegions(ctx, req.GetUsername(), regions)
	if err != nil {
		return &pb.UpdateUserRegionsResponse{}, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка при обновлении регионов пользователя",
			human_error.Internal,
		)
	}

	return &pb.UpdateUserRegionsResponse{
		Regions: updatedRegions.ToProto(),
	}, nil
}
