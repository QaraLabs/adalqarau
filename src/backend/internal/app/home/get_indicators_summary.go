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

func (impl *Implementation) GetIndicatorsSummary(
	ctx context.Context,
	req *connect.Request[pb.GetIndicatorsSummaryRequest],
) (*connect.Response[pb.GetIndicatorsSummaryResponse], error) {
	const op = "home.Implementation.GetIndicatorsSummary"

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить информацию о пользователе",
			human_error.Unauthorized,
		)
	}

	year := req.Msg.GetYear()
	if year <= 0 {
		return nil, human_error.BadRequest(nil, "Необходимо указать год")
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

	result, err := impl.svc.GetIndicatorsSummary(ctx, ctxInfo.Regions, year)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить статистику индикаторов",
			human_error.Internal,
		)
	}

	indicators := lo.Map(
		lo.Filter(result.Indicators, func(ind home.IndicatorSummary, _ int) bool {
			return access.CanViewAssignedScope(ind.Indicator)
		}),
		func(ind home.IndicatorSummary, _ int) *pb.IndicatorSummary {
			summary := &pb.IndicatorSummary{
				Indicator:  ind.Indicator,
				Label:      ind.Label,
				Pending:    ind.Pending,
				InProgress: ind.InProgress,
				Resolved:   ind.Resolved,
				Rejected:   ind.Rejected,
				Route:      ind.Route,
			}
			if ind.LastUpdated != nil {
				summary.LastUpdated = timestamppb.New(*ind.LastUpdated)
			}
			return summary
		},
	)

	return connect.NewResponse(&pb.GetIndicatorsSummaryResponse{
		Indicators:     indicators,
		AvailableYears: result.AvailableYears,
	}), nil
}
