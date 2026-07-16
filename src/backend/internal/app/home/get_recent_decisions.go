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

func (impl *Implementation) GetRecentDecisions(
	ctx context.Context,
	req *connect.Request[pb.GetRecentDecisionsRequest],
) (*connect.Response[pb.GetRecentDecisionsResponse], error) {
	const op = "home.Implementation.GetRecentDecisions"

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

	items, err := impl.svc.GetRecentDecisions(
		ctx,
		ctxInfo.Regions,
		access.LegacyEventIDs(),
		req.Msg.GetLimit(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить последние решения",
			human_error.Internal,
		)
	}

	result := lo.Map(items, func(item home.DecisionItem, _ int) *pb.DecisionItem {
		return &pb.DecisionItem{
			Indicator:      item.Indicator,
			IndicatorLabel: item.IndicatorLabel,
			EntityId:       item.EntityID,
			Status:         item.Status,
			ResolvedBy:     item.ResolvedBy,
			ResolvedAt:     timestamppb.New(item.ResolvedAt),
			Comment:        item.Comment,
			RegionName:     &item.RegionName,
		}
	})

	return connect.NewResponse(&pb.GetRecentDecisionsResponse{
		Items: result,
	}), nil
}
