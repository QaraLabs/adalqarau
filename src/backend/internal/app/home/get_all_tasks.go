package home

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (impl *Implementation) GetAllTasks(
	ctx context.Context,
	req *connect.Request[pb.GetAllTasksRequest],
) (*connect.Response[pb.GetAllTasksResponse], error) {
	const op = "home.Implementation.GetAllTasks"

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
	resolvedRegions, err := ctxInfo.Regions.ResolveRequestedInt32s(req.Msg.GetRegionIds())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Нет доступа к запрошенному региону",
			human_error.AccessDenied,
		)
	}
	regions := region.FromInt32s(lo.Map(resolvedRegions, func(id int, _ int) int32 { return int32(id) }))

	var assignedTo *string
	if req.Msg.GetAssignedTo() != "" {
		v := req.Msg.GetAssignedTo()
		assignedTo = &v
	}

	result, err := impl.svc.GetAllTasks(
		ctx,
		regions,
		access.TaskIndicatorIDs(),
		assignedTo,
		req.Msg.GetLimit(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить задачи команды",
			human_error.Internal,
		)
	}

	tasks := lo.Map(result.Tasks, func(task home.TeamTask, _ int) *pb.TeamTask {
		return &pb.TeamTask{
			AssignedTo:     task.AssignedTo,
			AssignedToName: task.AssignedToName,
			Indicator:      task.Indicator,
			EntityId:       task.EntityID,
			Description:    task.Description,
			MainValue:      task.MainValue,
			RegionName:     task.RegionName,
			AssignedAt:     timestamppb.New(task.AssignedAt),
		}
	})

	return connect.NewResponse(&pb.GetAllTasksResponse{
		Tasks: tasks,
		Total: result.Total,
	}), nil
}
