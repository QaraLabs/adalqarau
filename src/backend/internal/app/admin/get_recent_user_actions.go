package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	sharedpb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetRecentUserActions(
	ctx context.Context,
	req *connect.Request[pb.GetRecentUserActionsRequest],
) (*connect.Response[pb.GetRecentUserActionsResponse], error) {
	const op = "admin.Implementation.GetRecentUserActions"

	filter := admin.UserActionsFilter{
		Login: req.Msg.GetLogin(),
	}

	if req.Msg.GetPagination() != nil {
		filter.Page = req.Msg.GetPagination().GetPage()
		filter.Limit = req.Msg.GetPagination().GetLimit()
	}

	result, err := impl.svc.GetRecentUserActions(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить последние действия пользователей",
			human_error.Internal,
		)
	}

	actions := make([]*pb.UserAction, len(result.Actions))
	for idx, action := range result.Actions {
		actions[idx] = &pb.UserAction{
			Id:          action.ID,
			Login:       action.Login,
			FullName:    action.FullName,
			Indicator:   sharedpb.SortIndicator(action.Indicator),
			IndicatorId: action.IndicatorID,
			Status:      sharedpb.IndicatorStatus(action.Status),
			Reason:      action.Reason,
			CreatedAt:   action.CreatedAt.Format("2006-01-02 15:04:05"),
			IsLatest:    action.IsLatest,
		}
	}

	return connect.NewResponse(&pb.GetRecentUserActionsResponse{
		Actions: actions,
		Page: &sharedpb.PageDescriptor{
			CurrentPage:  result.CurrentPage,
			TotalPages:   result.TotalPages,
			TotalCount:   int32(result.TotalCount),
			CurrentLimit: result.Limit,
		},
	}), nil
}
