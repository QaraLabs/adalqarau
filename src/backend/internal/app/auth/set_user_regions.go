package auth

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) SetUserRegions(
	ctx context.Context,
	req *pb.UpdateUserRegionsRequest,
) (*pb.UpdateUserRegionsResponse, error) {
	const op = "auth.Implementation.SetUserRegions"

	// Call the service to set user regions
	updatedRegions, err := impl.svc.SetUserRegions(
		ctx,
		req.GetUsername(),
		region.FromProtoSlice(req.GetRegions()),
	)
	if err != nil {
		return &pb.UpdateUserRegionsResponse{
			Regions: []pbshared.Region{},
		}, human_error.GetHumanErrorOrWrap(op, err, "Ошибка при установке регионов пользователя", human_error.Internal)
	}

	return &pb.UpdateUserRegionsResponse{
		Regions: updatedRegions.ToProto(),
	}, nil
}
