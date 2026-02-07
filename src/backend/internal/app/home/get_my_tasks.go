package home

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/home/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) GetMyTasks(
	ctx context.Context,
	req *connect.Request[pb.GetMyTasksRequest],
) (*connect.Response[pb.GetMyTasksResponse], error) {
	const op = "GetMyTasks"

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о пользователе",
			human_error.Unauthorized,
		)
	}

	result, err := i.svc.GetMyTasks(ctx, ctxInfo.Username, ctxInfo.Regions, req.Msg.GetLimit())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить задачи",
			human_error.Internal,
		)
	}

	tasks := make([]*pb.MyTask, 0, len(result.Tasks))
	for _, task := range result.Tasks {
		tasks = append(tasks, &pb.MyTask{
			Indicator:   task.Indicator,
			EntityId:    task.EntityID,
			Description: task.Description,
			MainValue:   task.MainValue,
			AssignedAt:  timestamppb.New(task.AssignedAt),
			RegionName:  task.RegionName,
		})
	}

	return connect.NewResponse(&pb.GetMyTasksResponse{
		Tasks: tasks,
		Total: result.Total,
	}), nil
}
