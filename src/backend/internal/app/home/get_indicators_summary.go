package home

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/home/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) GetIndicatorsSummary(
	ctx context.Context,
	req *connect.Request[pb.GetIndicatorsSummaryRequest],
) (*connect.Response[pb.GetIndicatorsSummaryResponse], error) {
	const op = "GetIndicatorsSummary"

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

	result, err := i.svc.GetIndicatorsSummary(ctx, ctxInfo.Regions, year)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить статистику индикаторов",
			human_error.Internal,
		)
	}

	indicators := make([]*pb.IndicatorSummary, 0, len(result.Indicators))
	for _, ind := range result.Indicators {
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
		indicators = append(indicators, summary)
	}

	return connect.NewResponse(&pb.GetIndicatorsSummaryResponse{
		Indicators:     indicators,
		AvailableYears: result.AvailableYears,
	}), nil
}
