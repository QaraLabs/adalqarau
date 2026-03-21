package visualization

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/DACA-Project/daca/src/backend/internal/model/contract"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/DACA-Project/daca/src/backend/internal/service/home"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/samber/lo"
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

	indicators := lo.Map(result, func(ind homesvc.IndicatorYearData, _ int) *pb.IndicatorYearData {
		return &pb.IndicatorYearData{
			Indicator: ind.Indicator,
			Label:     ind.Label,
			Years: lo.Map(ind.Years, func(y homesvc.YearCount, _ int) *pb.YearCount {
				return &pb.YearCount{
					Year:  y.Year,
					Count: y.Count,
				}
			}),
		}
	})

	return connect.NewResponse(&pb.GetIndicatorsByYearResponse{
		Indicators:  indicators,
		LastUpdated: handlers.ResolveLastUpdated(ctx, i.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
