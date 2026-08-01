package partnershipintensity

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.GetFilterOptionsRequest],
) (*connect.Response[pb.GetFilterOptionsResponse], error) {
	const op = "partnership_intensity.Implementation.GetFilterOptions"

	options, err := handlers.BuildFilterOptions(ctx, op, []int32{}, []string{})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.GetFilterOptionsResponse{Options: options}), nil
}
