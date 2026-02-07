package home

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/home/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) GetRecentDecisions(
	ctx context.Context,
	req *connect.Request[pb.GetRecentDecisionsRequest],
) (*connect.Response[pb.GetRecentDecisionsResponse], error) {
	const op = "GetRecentDecisions"

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о пользователе",
			human_error.Unauthorized,
		)
	}

	items, err := i.svc.GetRecentDecisions(ctx, ctxInfo.Regions, req.Msg.GetLimit())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить последние решения",
			human_error.Internal,
		)
	}

	result := make([]*pb.DecisionItem, 0, len(items))
	for _, item := range items {
		decisionItem := &pb.DecisionItem{
			Indicator:      item.Indicator,
			IndicatorLabel: item.IndicatorLabel,
			EntityId:       item.EntityID,
			Status:         item.Status,
			ResolvedBy:     item.ResolvedBy,
			ResolvedAt:     timestamppb.New(item.ResolvedAt),
			Comment:        item.Comment,
			RegionName:     &item.RegionName,
		}
		result = append(result, decisionItem)
	}

	return connect.NewResponse(&pb.GetRecentDecisionsResponse{
		Items: result,
	}), nil
}
