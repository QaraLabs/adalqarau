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

func (impl *Implementation) GetMyTasks(
	ctx context.Context,
	req *connect.Request[pb.GetMyTasksRequest],
) (*connect.Response[pb.GetMyTasksResponse], error) {
	const op = "home.Implementation.GetMyTasks"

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

	result, err := impl.svc.GetMyTasks(
		ctx,
		ctxInfo.Username,
		ctxInfo.Regions,
		access.TaskIndicatorIDs(),
		req.Msg.GetLimit(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить задачи",
			human_error.Internal,
		)
	}

	tasks := lo.Map(result.Tasks, func(task home.MyTask, _ int) *pb.MyTask {
		return &pb.MyTask{
			Indicator:   task.Indicator,
			EntityId:    task.EntityID,
			Description: task.Description,
			MainValue:   task.MainValue,
			AssignedAt:  timestamppb.New(task.AssignedAt),
			RegionName:  task.RegionName,
		}
	})

	return connect.NewResponse(&pb.GetMyTasksResponse{
		Tasks: tasks,
		Total: result.Total,
	}), nil
}
