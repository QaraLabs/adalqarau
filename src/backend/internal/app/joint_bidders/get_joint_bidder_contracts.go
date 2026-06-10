package jointbidders

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/joint_bidders/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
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
	info, err := handlers.GetContextInfoSafely(ctx, op)
	if err != nil {
		return nil, err
	}
	year, err := handlers.ResolveHistoricalYear(ctx, req.Msg.GetYear())
	if err != nil {
		return nil, err
	}
	page, limit := jointContractPage(req.Msg.GetPagination())
	items, total, err := impl.svc.GetJointBidderContracts(
		ctx,
		req.Msg.GetParticipantBins(),
		year,
		info.Regions.ToInt32s(),
		limit,
		(page-1)*limit,
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить договоры",
			human_error.Internal,
		)
	}
	filter := export.GetIndicatorFilter{Page: page, Limit: limit}
	return connect.NewResponse(&pb.GetJointBidderContractsResponse{
		Contracts: new(contract.Contract).ToContractsProto(items),
		Page:      handlers.BuildPageDescriptor(int(total), &filter),
	}), nil
}

func jointContractPage(pagination *pbshared.PaginationRequest) (int32, int32) {
	page := int32(filters.DefaultPage)
	limit := int32(filters.DefaultLimit)
	if pagination != nil {
		if pagination.GetPage() > 0 {
			page = pagination.GetPage()
		}
		if pagination.GetLimit() >= filters.MinLimit && pagination.GetLimit() <= filters.MaxLimit {
			limit = pagination.GetLimit()
		}
	}
	return page, limit
}
