package joint_bidders

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/joint_bidders/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (i *Implementation) GetJointBidders(
	ctx context.Context,
	req *connect.Request[pb.GetJointBiddersRequest],
) (*connect.Response[pb.GetJointBiddersResponse], error) {
	const op = "GetFrequentCobidders"

	response, err := handlers.ProcessGetContracts(
		ctx,
		op,
		handlers.GetContractsRequest{
			Pagination:       req.Msg.GetPagination(),
			SortCriteria:     req.Msg.GetSortCriteria(),
			SearchText:       req.Msg.GetSearchText(),
			Year:             req.Msg.GetYear(),
			Status:           int32(req.Msg.GetStatus()),
			FilterBINs:       req.Msg.GetFilterBins(),
			ParticipantCount: req.Msg.GetParticipantCount(),
		},
		pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
		i.svc.GetFrequentCobidders,
		new(analysis.FrequentCobidder).ToProtoSlice,
		func(pbCobidders []*pb.JointBidder, page *pbshared.PageDescriptor) *pb.GetJointBiddersResponse {
			return &pb.GetJointBiddersResponse{
				JointBidders: pbCobidders,
				Page:         page,
				LastUpdated:  handlers.ResolveLastUpdated(ctx, i.svc.GetLastUpdatedAt, op),
			}
		},
		"Нет доступных 'Частых совместных участников'",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(response), nil
}
