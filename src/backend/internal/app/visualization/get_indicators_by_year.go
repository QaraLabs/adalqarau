package visualization

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/DACA-Project/daca/src/backend/internal/model/contract"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetIndicatorsByYear(
	ctx context.Context,
	req *connect.Request[pb.GetIndicatorsByYearRequest],
) (*connect.Response[pb.GetIndicatorsByYearResponse], error) {
	const op = "GetIndicatorsByYear"

	fromYear := req.Msg.GetFromYear()
	if fromYear == 0 {
		fromYear = contract.MinFinYear
	}

	toYear := req.Msg.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	// includeEarlyYearData = false for visualization (we want exact year range)
	result, err := i.svc.GetIndicatorsByYear(ctx, fromYear, toYear, false)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить индикаторы по годам",
			human_error.Internal,
		)
	}

	indicators := make([]*pb.IndicatorYearData, 0, len(result))
	for _, ind := range result {
		years := make([]*pb.YearCount, 0, len(ind.Years))
		for _, y := range ind.Years {
			years = append(years, &pb.YearCount{
				Year:  y.Year,
				Count: y.Count,
			})
		}
		indicators = append(indicators, &pb.IndicatorYearData{
			Indicator: ind.Indicator,
			Label:     ind.Label,
			Years:     years,
		})
	}

	return connect.NewResponse(&pb.GetIndicatorsByYearResponse{
		Indicators:  indicators,
		LastUpdated: handlers.ResolveLastUpdated(ctx, i.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
