package super_dumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/analysis"

	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/super_dumping/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetSuperDumpingContracts(
	ctx context.Context,
	req *connect.Request[pb.GetSuperDumpingContractsRequest],
) (*connect.Response[pb.GetSuperDumpingContractsResponse], error) {
	const op = "GetDumpingContracts"

	result, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			// Legacy fields for backward compatibility
			Page:  req.Msg.GetPage(),  //nolint:staticcheck // legacy field
			Limit: req.Msg.GetLimit(), //nolint:staticcheck // legacy field
			// New structured pagination
			Pagination:      req.Msg.GetPagination(),
			SortCriteria:    req.Msg.GetSortCriteria(),
			SearchText:      req.Msg.GetSearchText(),
			Year:            req.Msg.GetYear(),
			FaktTradeMethod: req.Msg.GetFaktTradeMethod(),
			Status:          int32(req.Msg.GetStatus()),
		},
		pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		i.svc.GetDumpingContracts,
		new(analysis.DumpingContract).ToProtoSlice,
		func(pbContracts []*pb.SuperDumpingContract, page *pbshared.PageDescriptor) interface{} {
			return &pb.GetSuperDumpingContractsResponse{
				Contracts:   pbContracts,
				Page:        page,
				LastUpdated: handlers.ResolveLastUpdated(ctx, i.svc.GetLastUpdatedAt, op),
			}
		},
		"Нет доступных 'Сверх демпинговых договоров'",
	)
	if err != nil {
		return nil, err
	}

	response, ok := result.(*pb.GetSuperDumpingContractsResponse)
	if !ok {
		return nil, human_error.Internal(nil, "Unexpected response type")
	}
	return connect.NewResponse(response), nil
}
