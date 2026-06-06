package minimal_dumping

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetMinimalDumpingFaktTradeMethods(
	ctx context.Context,
	_ *connect.Request[pb.GetMinimalDumpingFaktTradeMethodsRequest],
) (*connect.Response[pb.GetMinimalDumpingFaktTradeMethodsResponse], error) {
	const op = "minimal_dumping.Implementation.GetMinimalDumpingFaktTradeMethods"

	result, err := handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		impl.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetMinimalDumpingFaktTradeMethodsResponse {
			return &pb.GetMinimalDumpingFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(result), nil
}
