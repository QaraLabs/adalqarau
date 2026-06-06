package joint_bidders

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/joint_bidders/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) UpdateJointBidder(
	ctx context.Context,
	req *connect.Request[pb.UpdateJointBidderRequest],
) (*connect.Response[pb.UpdateJointBidderResponse], error) {
	const op = "joint_bidders.Implementation.UpdateJointBidder"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}

	reason := req.Msg.GetReason()
	assignedTo := req.Msg.GetAssignedTo()
	updateRequest := handlers.ContractUpdateRequest{
		ID:               req.Msg.GetId(),
		Status:           int32(req.Msg.GetStatus()),
		ParticipantCount: req.Msg.GetParticipantCount(),
	}
	if req.Msg.Reason != nil {
		updateRequest.Reason = &reason
	}
	if req.Msg.AssignedTo != nil {
		updateRequest.AssignedTo = &assignedTo
	}

	resp, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		updateRequest,
		export.IndicatorFrequentCobidders,
		impl.svc.UpdateFrequentCobidder,
		func() *pb.UpdateJointBidderResponse {
			return &pb.UpdateJointBidderResponse{}
		},
		"Не удалось обновить 'Частых совместных участников'",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
