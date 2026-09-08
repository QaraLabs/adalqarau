package jointbidders

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const minimumContractParticipants = 2

func (impl *Implementation) GetJointBidderContracts(
	ctx context.Context,
	req *connect.Request[pb.GetJointBidderContractsRequest],
) (*connect.Response[pb.GetJointBidderContractsResponse], error) {
	const op = "joint_bidders.Implementation.GetJointBidderContracts"

	if len(req.Msg.GetParticipantBins()) < minimumContractParticipants {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			nil,
			"Укажите не менее двух участников",
			human_error.BadRequest,
		)
	}
	if req.Msg.Month != nil && (*req.Msg.Month < 0 || *req.Msg.Month > 12) {
		return nil, human_error.BadRequest(nil, "Месяц должен быть от 0 до 12")
	}
	info, err := handlers.GetContextInfoSafely(ctx, op)
	if err != nil {
		return nil, err
	}
	year, err := handlers.ResolveHistoricalYear(ctx, req.Msg.GetYear())
	if err != nil {
		return nil, err
	}
	pagination, err := filters.NormalizePagination(
		req.Msg.GetPagination().GetPage(),
		req.Msg.GetPagination().GetLimit(),
	)
	if err != nil {
		return nil, human_error.BadRequest(err, "Некорректные параметры пагинации")
	}
	items, total, err := impl.svc.GetJointBidderContracts(
		ctx,
		req.Msg.GetParticipantBins(),
		year,
		req.Msg.Month,
		info.Regions.ToInt32s(),
		pagination.Limit,
		pagination.Offset,
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить договоры",
			human_error.Internal,
		)
	}
	filter := export.GetIndicatorFilter{Page: pagination.Page, Limit: pagination.Limit}
	return connect.NewResponse(&pb.GetJointBidderContractsResponse{
		Contracts: protomapping.ContractsToProto(items),
		Page:      handlers.BuildPageDescriptor(int(total), &filter),
	}), nil
}
