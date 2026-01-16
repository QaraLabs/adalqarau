package joint_bidders

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/export"
	pb "github.com/DACA-Project/daca-api/internal/pb/joint_bidders/v1"
	"github.com/DACA-Project/daca-api/internal/tools/context_info"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) UpdateJointBidder(
	ctx context.Context,
	req *pb.UpdateJointBidderRequest,
) (*pb.UpdateJointBidderResponse, error) {
	const op = "UpdateFrequentCobidder"

	roles, _ := ctx.Value(context_info.RolesContextKey).(auth.UserRoles)
	if roles.IsViewer() {
		return nil, errors.New("доступ запрещён: роль 'viewer' разрешает только чтение")
	}

	return handlers.ProcessContractUpdate(
		ctx,
		op,
		handlers.ContractUpdateRequest{
			ID:               req.GetId(),
			Status:           int32(req.GetStatus()),
			Reason:           req.Reason,     //nolint:protogetter // GetReason() returns string, need *string
			AssignedTo:       req.AssignedTo, //nolint:protogetter // AssignedTo is *string
			ParticipantCount: req.GetParticipantCount(),
		},
		export.IndicatorFrequentCobidders,
		i.svc.UpdateFrequentCobidder,
		func() *pb.UpdateJointBidderResponse {
			return &pb.UpdateJointBidderResponse{}
		},
		"Не удалось обновить 'Частых совместных участников'",
	)
}
