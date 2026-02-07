package home

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/home/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) GetMyActivity(
	ctx context.Context,
	req *connect.Request[pb.GetMyActivityRequest],
) (*connect.Response[pb.GetMyActivityResponse], error) {
	const op = "GetMyActivity"

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о пользователе",
			human_error.Unauthorized,
		)
	}

	items, err := i.svc.GetMyActivity(ctx, ctxInfo.Username, req.Msg.GetLimit())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить активность",
			human_error.Internal,
		)
	}

	result := make([]*pb.ActivityItem, 0, len(items))
	for _, item := range items {
		activityItem := &pb.ActivityItem{
			Id:          item.ID,
			Timestamp:   timestamppb.New(item.Timestamp),
			Action:      item.Action,
			ActionLabel: item.ActionLabel,
			Indicator:   item.Indicator,
			EntityId:    item.EntityID,
			EntityLabel: item.EntityLabel,
			Comment:     item.Comment,
		}
		result = append(result, activityItem)
	}

	return connect.NewResponse(&pb.GetMyActivityResponse{
		Items: result,
	}), nil
}
