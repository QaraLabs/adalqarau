package minimal_dumping

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/minimal_dumping/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) GetMinimalDumpingYears(
	ctx context.Context,
	_ *connect.Request[pb.GetMinimalDumpingYearsRequest],
) (*connect.Response[pb.GetMinimalDumpingYearsResponse], error) {
	const op = "GetMinimalDumpingContractsYears"

	result, err := handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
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
