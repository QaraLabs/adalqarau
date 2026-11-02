package superdumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func (impl *Implementation) GetSuperDumpingContracts(
	ctx context.Context,
	req *connect.Request[pb.GetSuperDumpingContractsRequest],
) (*connect.Response[pb.GetSuperDumpingContractsResponse], error) {
	const op = "super_dumping.Implementation.GetSuperDumpingContracts"

	list, err := request.ListIndicator(ctx, impl.logger, impl.svc, request.FilterRequest{
		Operation:     op,
		Pagination:    req.Msg.GetPagination(),
		Sort:          req.Msg.GetSort(),
		CommonFilters: req.Msg.GetCommonFilters(),
		Indicator:     pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
	})
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.GetSuperDumpingContractsResponse{
		Contracts:   toProtoDumpingContracts(list.Items),
		Page:        list.Page,
		LastUpdated: list.LastUpdated,
	}), nil
}
