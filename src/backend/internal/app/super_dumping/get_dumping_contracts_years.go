package super_dumping

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetSuperDumpingYears(
	ctx context.Context,
	_ *connect.Request[pb.GetSuperDumpingYearsRequest],
) (*connect.Response[pb.GetSuperDumpingYearsResponse], error) {
	const op = "super_dumping.Implementation.GetSuperDumpingYears"

	result, err := handlers.HandleYearsRequest(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		func(years []int32) *pb.GetSuperDumpingYearsResponse {
			return &pb.GetSuperDumpingYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(result), nil
}
