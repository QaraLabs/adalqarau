package auth

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/region"
	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) SetUserRegions(
	ctx context.Context,
	req *pb.UpdateUserRegionsRequest,
) (*pb.UpdateUserRegionsResponse, error) {
	const op = "SetUserRegions"

	// Call the service to set user regions
	updatedRegions, err := i.svc.SetUserRegions(
		ctx,
		req.GetUsername(),
		region.FromProtoSlice(req.GetRegions()),
	)
	if err != nil {
		return &pb.UpdateUserRegionsResponse{
			Regions: []pb_shared.Region{},
		}, human_error.GetHumanErrorOrWrap(op, err, "Ошибка при установке регионов пользователя", human_error.Internal)
	}

	return &pb.UpdateUserRegionsResponse{
		Regions: updatedRegions.ToProto(),
	}, nil
}
