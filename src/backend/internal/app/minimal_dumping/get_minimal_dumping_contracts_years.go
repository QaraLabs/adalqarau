package minimal_dumping

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetMinimalDumpingYears(
	ctx context.Context,
	_ *connect.Request[pb.GetMinimalDumpingYearsRequest],
) (*connect.Response[pb.GetMinimalDumpingYearsResponse], error) {
	const op = "minimal_dumping.Implementation.GetMinimalDumpingYears"

	result, err := handlers.HandleYearsRequest(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		func(years []int32) *pb.GetMinimalDumpingYearsResponse {
			return &pb.GetMinimalDumpingYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(result), nil
}
