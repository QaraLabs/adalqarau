package super_dumping

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetSuperDumpingFaktTradeMethods(
	ctx context.Context,
	_ *connect.Request[pb.GetSuperDumpingFaktTradeMethodsRequest],
) (*connect.Response[pb.GetSuperDumpingFaktTradeMethodsResponse], error) {
	const op = "super_dumping.Implementation.GetSuperDumpingFaktTradeMethods"

	result, err := handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		impl.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetSuperDumpingFaktTradeMethodsResponse {
			return &pb.GetSuperDumpingFaktTradeMethodsResponse{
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
