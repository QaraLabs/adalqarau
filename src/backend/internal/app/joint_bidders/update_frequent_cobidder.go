package joint_bidders

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/export"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/joint_bidders/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
)

func (i *Implementation) UpdateJointBidder(
	ctx context.Context,
	req *connect.Request[pb.UpdateJointBidderRequest],
) (*connect.Response[pb.UpdateJointBidderResponse], error) {
	const op = "UpdateFrequentCobidder"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, errors.New("доступ запрещён: роль 'viewer' разрешает только чтение")
	}

	resp, err := handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:               req.Msg.GetId(),
			Status:           int32(req.Msg.GetStatus()),
			Reason:           req.Msg.Reason,     //nolint:protogetter // GetReason() returns string, need *string
			AssignedTo:       req.Msg.AssignedTo, //nolint:protogetter // AssignedTo is *string
			ParticipantCount: req.Msg.GetParticipantCount(),
		},
		export.IndicatorFrequentCobidders,
		i.svc.UpdateFrequentCobidder,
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
