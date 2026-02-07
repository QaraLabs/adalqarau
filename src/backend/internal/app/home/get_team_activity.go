package home

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/home/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) GetTeamActivity(
	ctx context.Context,
	req *connect.Request[pb.GetTeamActivityRequest],
) (*connect.Response[pb.GetTeamActivityResponse], error) {
	const op = "GetTeamActivity"

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о пользователе",
			human_error.Unauthorized,
		)
	}

	// Check admin role
	if !ctxInfo.Roles.IsAdmin() {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			errors.New("доступ запрещён"),
			"Метод доступен только для администраторов",
			human_error.AccessDenied,
		)
	}

	var username *string
	if req.Msg.GetUsername() != "" {
		v := req.Msg.GetUsername()
		username = &v
	}

	items, err := i.svc.GetTeamActivity(ctx, username, req.Msg.GetLimit())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить активность команды",
			human_error.Internal,
		)
	}

	result := make([]*pb.TeamActivityItem, 0, len(items))
	for _, item := range items {
		activityItem := &pb.TeamActivityItem{
			Id:              item.ID,
			Timestamp:       timestamppb.New(item.Timestamp),
			Username:        item.Username,
			UserDisplayName: item.Username, // For now use username as display name
			Action:          item.Action,
			ActionLabel:     item.ActionLabel,
			Indicator:       item.Indicator,
			EntityId:        item.EntityID,
			EntityLabel:     item.EntityLabel,
			Comment:         item.Comment,
			RegionName:      item.RegionName,
		}
		result = append(result, activityItem)
	}

	return connect.NewResponse(&pb.GetTeamActivityResponse{
		Items: result,
	}), nil
}
