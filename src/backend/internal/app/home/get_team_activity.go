package home

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/samber/lo"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (impl *Implementation) GetTeamActivity(
	ctx context.Context,
	req *connect.Request[pb.GetTeamActivityRequest],
) (*connect.Response[pb.GetTeamActivityResponse], error) {
	const op = "home.Implementation.GetTeamActivity"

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
	access, err := impl.resolveIndicatorAccess(ctx, ctxInfo)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось проверить доступ к индикаторам",
			human_error.Internal,
		)
	}

	var username *string
	if req.Msg.GetUsername() != "" {
		v := req.Msg.GetUsername()
		username = &v
	}

	items, err := impl.svc.GetTeamActivity(
		ctx,
		username,
		ctxInfo.Regions,
		access.LegacyEventIDs(),
		req.Msg.GetLimit(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить активность команды",
			human_error.Internal,
		)
	}

	result := lo.Map(items, func(item home.ActivityItem, _ int) *pb.TeamActivityItem {
		return &pb.TeamActivityItem{
			Id:              item.ID,
			Timestamp:       timestamppb.New(item.Timestamp),
			Username:        item.Username,
			UserDisplayName: item.Username,
			Action:          item.Action,
			ActionLabel:     item.ActionLabel,
			Indicator:       item.Indicator,
			EntityId:        item.EntityID,
			EntityLabel:     item.EntityLabel,
			Comment:         item.Comment,
			RegionName:      item.RegionName,
		}
	})

	return connect.NewResponse(&pb.GetTeamActivityResponse{
		Items: result,
	}), nil
}
