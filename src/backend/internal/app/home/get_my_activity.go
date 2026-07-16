package home

import (
	"context"

	"connectrpc.com/connect"
	"github.com/samber/lo"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (impl *Implementation) GetMyActivity(
	ctx context.Context,
	req *connect.Request[pb.GetMyActivityRequest],
) (*connect.Response[pb.GetMyActivityResponse], error) {
	const op = "home.Implementation.GetMyActivity"

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о пользователе",
			human_error.Unauthorized,
		)
	}
	access, err := impl.resolveIndicatorAccess(ctx, ctxInfo)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось проверить доступ к индикаторам",
			human_error.Internal,
		)
	}

	items, err := impl.svc.GetMyActivity(
		ctx,
		ctxInfo.Username,
		ctxInfo.Regions,
		access.LegacyEventIDs(),
		req.Msg.GetLimit(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить активность",
			human_error.Internal,
		)
	}

	result := lo.Map(items, func(item home.ActivityItem, _ int) *pb.ActivityItem {
		return &pb.ActivityItem{
			Id:          item.ID,
			Timestamp:   timestamppb.New(item.Timestamp),
			Action:      item.Action,
			ActionLabel: item.ActionLabel,
			Indicator:   item.Indicator,
			EntityId:    item.EntityID,
			EntityLabel: item.EntityLabel,
			Comment:     item.Comment,
		}
	})

	return connect.NewResponse(&pb.GetMyActivityResponse{
		Items: result,
	}), nil
}
