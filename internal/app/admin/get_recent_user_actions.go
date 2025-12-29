package admin

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/admin/v1"
	sharedpb "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/service/admin"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetRecentUserActions(
	ctx context.Context,
	req *pb.GetRecentUserActionsRequest,
) (*pb.GetRecentUserActionsResponse, error) {
	const op = "GetRecentUserActions"

	filter := admin.UserActionsFilter{
		Login: req.GetLogin(),
	}

	if req.GetPagination() != nil {
		filter.Page = req.GetPagination().GetPage()
		filter.Limit = req.GetPagination().GetLimit()
	}

	result, err := i.svc.GetRecentUserActions(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить последние действия пользователей",
			human_error.Internal,
		)
	}

	actions := make([]*pb.UserAction, len(result.Actions))
	for i, action := range result.Actions {
		actions[i] = &pb.UserAction{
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

	return &pb.GetRecentUserActionsResponse{
		Actions: actions,
		Page: &sharedpb.PageDescriptor{
			CurrentPage:  result.CurrentPage,
			TotalPages:   result.TotalPages,
			TotalCount:   int32(result.TotalCount),
			CurrentLimit: result.Limit,
		},
	}, nil
}
